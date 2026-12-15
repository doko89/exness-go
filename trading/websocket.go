package trading

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// The OpenAPI models the WebSocket subscription commands as POST operations;
// on the wire they are JSON messages over a WebSocket stream opened with a
// signed GET handshake (all six EXN-* headers, empty idempotency key). This
// file is a minimal standard-library-only RFC 6455 client: handshake, masked
// text frames, fragmentation, ping/pong and close. There is no replay: after
// reconnecting, resubscribe and reconcile from a fresh snapshot.

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// DefaultMaxMessageSize caps one incoming message (all its fragments
// together) unless changed with SetMaxMessageSize.
const DefaultMaxMessageSize = 16 << 20

const (
	opContinuation = 0x0
	opText         = 0x1
	opBinary       = 0x2
	opClose        = 0x8
	opPing         = 0x9
	opPong         = 0xA

	maxControlPayload   = 125
	controlWriteTimeout = 10 * time.Second
	closeTimeout        = time.Second
)

// ErrMessageTooLarge is returned by Read when an incoming message exceeds the
// size limit. The connection is unusable afterwards.
var ErrMessageTooLarge = errors.New("trading: websocket message exceeds the size limit")

// errClosing is returned by writes after a close frame has been sent.
var errClosing = errors.New("trading: websocket connection is closing")

// WSClient is one WebSocket connection to a server-events or ticks stream.
//
// Send and Close may be called concurrently with each other and with Read,
// but Read itself must not be called from more than one goroutine at a time.
// Read answers pings, so keep a goroutine reading while the stream is open.
//
// Once Read returns an error (including a cancelled ctx or io.EOF after a
// close frame) the stream position is lost and every later Read returns the
// same error: close the client, dial again, resubscribe and reconcile from a
// fresh snapshot.
type WSClient struct {
	conn net.Conn
	br   *bufio.Reader

	maxMessage int64
	readErr    error // sticky; owned by the Read goroutine

	wmu       sync.Mutex // serializes writes; guards closeSent
	closeSent bool

	closeOnce sync.Once
	closeErr  error
}

// DialEvents opens the server-events stream for an account
// (transactions, account_state, instruments, hmr).
func (c *Client) DialEvents(ctx context.Context, accountID string) (*WSClient, error) {
	return c.dial(ctx, "/v1/server-events/accounts/"+url.PathEscape(accountID)+"/ws/events")
}

// DialTicks opens the ticks stream for an account.
func (c *Client) DialTicks(ctx context.Context, accountID string) (*WSClient, error) {
	return c.dial(ctx, "/v1/server-events/accounts/"+url.PathEscape(accountID)+"/ws/ticks")
}

func (c *Client) dial(ctx context.Context, streamPath string) (*WSClient, error) {
	u, err := url.Parse(c.Raw().BaseURL())
	if err != nil {
		return nil, fmt.Errorf("trading: parse base URL: %w", err)
	}
	var useTLS bool
	var defaultPort string
	switch strings.ToLower(u.Scheme) {
	case "https", "wss":
		useTLS, defaultPort = true, "443"
	case "http", "ws":
		defaultPort = "80"
	default:
		return nil, fmt.Errorf("trading: unsupported base URL scheme %q for websocket", u.Scheme)
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("trading: base URL %q has no host", c.Raw().BaseURL())
	}
	port := u.Port()
	if port == "" {
		port = defaultPort
	}
	addr := net.JoinHostPort(u.Hostname(), port)
	// Keep any path prefix of the base URL, as the REST client does. The
	// signed path is exactly the request target sent in the handshake.
	path := strings.TrimRight(u.EscapedPath(), "/") + streamPath

	netDialer := &net.Dialer{}
	var conn net.Conn
	if useTLS {
		tlsDialer := &tls.Dialer{
			NetDialer: netDialer,
			Config:    &tls.Config{ServerName: u.Hostname(), MinVersion: tls.VersionTLS12},
		}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = netDialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return nil, fmt.Errorf("trading: dial websocket: %w", err)
	}
	ws := &WSClient{conn: conn, br: bufio.NewReader(conn), maxMessage: DefaultMaxMessageSize}
	err = withContext(ctx, conn.SetDeadline, func() error { return ws.handshake(c, u.Host, path) })
	if err != nil {
		conn.Close()
		return nil, err
	}
	return ws, nil
}

// withContext runs fn, a blocking operation on the connection, so that ctx's
// deadline and cancellation interrupt it through setDeadline.
func withContext(ctx context.Context, setDeadline func(time.Time) error, fn func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dl, _ := ctx.Deadline() // zero time when there is none
	_ = setDeadline(dl)
	interrupted := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = setDeadline(time.Unix(1, 0)) // in the past: unblock pending I/O now
		close(interrupted)
	})
	err := fn()
	if !stop() {
		<-interrupted
	}
	_ = setDeadline(time.Time{})
	if err != nil && ctx.Err() != nil {
		return fmt.Errorf("trading: websocket: %w", ctx.Err())
	}
	return err
}

func (ws *WSClient) handshake(c *Client, host, path string) error {
	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		return err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes[:])
	headers := c.Raw().SignedHeaders(http.MethodGet, path, nil, "")
	var b strings.Builder
	fmt.Fprintf(&b, "GET %s HTTP/1.1\r\n", path)
	fmt.Fprintf(&b, "Host: %s\r\n", host)
	for name, value := range headers {
		fmt.Fprintf(&b, "%s: %s\r\n", name, value)
	}
	fmt.Fprintf(&b, "User-Agent: %s\r\n", c.Raw().UserAgent())
	b.WriteString("Upgrade: websocket\r\nConnection: Upgrade\r\n")
	fmt.Fprintf(&b, "Sec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", key)
	if _, err := io.WriteString(ws.conn, b.String()); err != nil {
		return fmt.Errorf("trading: websocket handshake: %w", err)
	}

	// A 101 response has no body, so ReadResponse leaves any frames that
	// follow it buffered in ws.br.
	resp, err := http.ReadResponse(ws.br, &http.Request{Method: http.MethodGet})
	if err != nil {
		return fmt.Errorf("trading: websocket handshake: %w", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		resp.Body.Close()
		msg := fmt.Sprintf("trading: websocket handshake rejected: %s", resp.Status)
		if trimmed := strings.TrimSpace(string(body)); trimmed != "" {
			msg += ": " + trimmed
		}
		return errors.New(msg)
	}
	if !strings.EqualFold(resp.Header.Get("Upgrade"), "websocket") || !headerHasToken(resp.Header, "Connection", "upgrade") {
		return errors.New("trading: websocket handshake: missing Upgrade/Connection headers")
	}
	sum := sha1.Sum([]byte(key + wsGUID))
	if resp.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(sum[:]) {
		return errors.New("trading: websocket handshake: bad Sec-WebSocket-Accept")
	}
	return nil
}

func headerHasToken(h http.Header, name, token string) bool {
	for _, v := range h.Values(name) {
		for _, t := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(t), token) {
				return true
			}
		}
	}
	return false
}

// SetMaxMessageSize changes the incoming message size limit (default
// DefaultMaxMessageSize; n <= 0 restores it). Call it before the first Read.
func (ws *WSClient) SetMaxMessageSize(n int64) {
	if n <= 0 {
		n = DefaultMaxMessageSize
	}
	ws.maxMessage = n
}

// Close sends a normal-closure close frame (best effort, bounded by a short
// timeout) and closes the connection. It is safe to call more than once.
func (ws *WSClient) Close() error {
	ws.closeOnce.Do(func() {
		// Skip the close frame rather than wait behind a stuck writer;
		// closing the connection unblocks that writer.
		if ws.wmu.TryLock() {
			ctx, cancel := context.WithTimeout(context.Background(), closeTimeout)
			_ = ws.writeFrameLocked(ctx, opClose, []byte{0x03, 0xE8}) // 1000
			cancel()
			ws.wmu.Unlock()
		}
		ws.closeErr = ws.conn.Close()
	})
	return ws.closeErr
}

// Send writes one JSON text message. ctx bounds the write.
func (ws *WSClient) Send(ctx context.Context, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return ws.writeFrame(ctx, opText, data)
}

// Read returns the next complete message payload. Ping frames are answered
// with pong automatically. ctx's deadline and cancellation interrupt the
// read; see WSClient for what happens to the connection after an error.
func (ws *WSClient) Read(ctx context.Context) (json.RawMessage, error) {
	if ws.readErr != nil {
		return nil, ws.readErr
	}
	var message []byte
	err := withContext(ctx, ws.conn.SetReadDeadline, func() error {
		var err error
		message, err = ws.readMessage()
		return err
	})
	if err != nil {
		ws.readErr = err
		return nil, err
	}
	return json.RawMessage(message), nil
}

func (ws *WSClient) readMessage() ([]byte, error) {
	var message []byte
	inMessage := false
	for {
		fin, opcode, payload, err := ws.readFrame(int64(len(message)))
		if err != nil {
			return nil, err
		}
		switch opcode {
		case opPing:
			if err := ws.writeControl(opPong, payload); err != nil && !errors.Is(err, errClosing) {
				return nil, err
			}
		case opPong:
			// unsolicited pong: ignore
		case opClose:
			var reply []byte
			if len(payload) >= 2 {
				reply = payload[:2] // echo the status code
			}
			_ = ws.writeControl(opClose, reply)
			return nil, io.EOF
		case opText, opBinary:
			if inMessage {
				return nil, errors.New("trading: websocket: new message started inside a fragmented message")
			}
			message, inMessage = payload, true
			if fin {
				return message, nil
			}
		case opContinuation:
			if !inMessage {
				return nil, errors.New("trading: websocket: continuation frame without a message")
			}
			message = append(message, payload...)
			if fin {
				return message, nil
			}
		default:
			return nil, fmt.Errorf("trading: unexpected websocket opcode %d", opcode)
		}
	}
}

// writeControl sends a control frame from the Read goroutine, bounded by a
// fixed timeout so a stalled peer cannot block reading forever.
func (ws *WSClient) writeControl(opcode byte, payload []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), controlWriteTimeout)
	defer cancel()
	return ws.writeFrame(ctx, opcode, payload)
}

func (ws *WSClient) writeFrame(ctx context.Context, opcode byte, payload []byte) error {
	ws.wmu.Lock()
	defer ws.wmu.Unlock()
	return ws.writeFrameLocked(ctx, opcode, payload)
}

func (ws *WSClient) writeFrameLocked(ctx context.Context, opcode byte, payload []byte) error {
	if ws.closeSent {
		if opcode == opClose {
			return nil
		}
		return errClosing
	}
	var maskKey [4]byte
	if _, err := rand.Read(maskKey[:]); err != nil {
		return err
	}
	l := len(payload)
	frame := make([]byte, 0, 14+l)
	frame = append(frame, 0x80|opcode) // FIN set; client frames are masked
	switch {
	case l < 126:
		frame = append(frame, 0x80|byte(l))
	case l < 65536:
		frame = append(frame, 0x80|126, byte(l>>8), byte(l))
	default:
		frame = append(frame, 0x80|127)
		frame = binary.BigEndian.AppendUint64(frame, uint64(l))
	}
	frame = append(frame, maskKey[:]...)
	for i, p := range payload {
		frame = append(frame, p^maskKey[i%4])
	}
	if opcode == opClose {
		ws.closeSent = true
	}
	return withContext(ctx, ws.conn.SetWriteDeadline, func() error {
		_, err := ws.conn.Write(frame)
		return err
	})
}

// readFrame reads one frame. already is the size of the message assembled so
// far, used to enforce the message size limit before allocating.
func (ws *WSClient) readFrame(already int64) (fin bool, opcode byte, payload []byte, err error) {
	var head [2]byte
	if _, err := io.ReadFull(ws.br, head[:]); err != nil {
		return false, 0, nil, err
	}
	fin = head[0]&0x80 != 0
	opcode = head[0] & 0x0F
	masked := head[1]&0x80 != 0
	length := uint64(head[1] & 0x7F)
	switch length {
	case 126:
		var b [2]byte
		if _, err := io.ReadFull(ws.br, b[:]); err != nil {
			return false, 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err := io.ReadFull(ws.br, b[:]); err != nil {
			return false, 0, nil, err
		}
		length = binary.BigEndian.Uint64(b[:])
	}
	if opcode >= opClose {
		if !fin || length > maxControlPayload {
			return false, 0, nil, fmt.Errorf("trading: websocket: invalid control frame (opcode %d, %d bytes)", opcode, length)
		}
	} else if length > uint64(ws.maxMessage-already) {
		return false, 0, nil, ErrMessageTooLarge
	}
	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(ws.br, maskKey[:]); err != nil {
			return false, 0, nil, err
		}
	}
	payload = make([]byte, length)
	if _, err := io.ReadFull(ws.br, payload); err != nil {
		return false, 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return fin, opcode, payload, nil
}

// ---- Subscription commands ----

type subscribeCommand struct {
	ID        string `json:"id"`
	Subscribe any    `json:"subscribe"`
}
type unsubscribeCommand struct {
	ID          string `json:"id"`
	Unsubscribe any    `json:"unsubscribe"`
}

// SubscribeTransactions subscribes to transaction events; the server replies
// with a trading_state_snapshot baseline.
func (ws *WSClient) SubscribeTransactions(ctx context.Context, id string) error {
	return ws.Send(ctx, subscribeCommand{ID: id, Subscribe: map[string]string{"event": "transactions"}})
}

// SubscribeAccountState subscribes to periodic account_state_event updates.
func (ws *WSClient) SubscribeAccountState(ctx context.Context, id string) error {
	return ws.Send(ctx, subscribeCommand{ID: id, Subscribe: map[string]string{"event": "account_state"}})
}

// SubscribeInstruments subscribes to instrument condition updates; pass
// []string{"all"} for every available instrument.
func (ws *WSClient) SubscribeInstruments(ctx context.Context, id string, instruments []string) error {
	return ws.Send(ctx, subscribeCommand{ID: id, Subscribe: map[string]any{"event": "instruments", "instruments": instruments}})
}

// SubscribeHMR subscribes to High Margin Requirement periods for the given
// instruments (no "all" wildcard for hmr).
func (ws *WSClient) SubscribeHMR(ctx context.Context, id string, instruments []string) error {
	return ws.Send(ctx, subscribeCommand{ID: id, Subscribe: map[string]any{"event": "hmr", "instruments": instruments}})
}

// SubscribeTicks subscribes the ticks stream to instruments. When
// sendLast is true the latest available tick for each newly subscribed
// instrument is delivered subject to the account tick delivery policy.
func (ws *WSClient) SubscribeTicks(ctx context.Context, id string, instruments []string, sendLast bool) error {
	return ws.Send(ctx, subscribeCommand{ID: id, Subscribe: map[string]any{
		"event": "ticks", "instruments": instruments, "send-last-ticks-on-subscribe": sendLast,
	}})
}

// UnsubscribeInstruments removes instruments (or ["all"]) from the active
// instruments subscription.
func (ws *WSClient) UnsubscribeInstruments(ctx context.Context, id string, instruments []string) error {
	return ws.Send(ctx, unsubscribeCommand{ID: id, Unsubscribe: map[string]any{"event": "instruments", "instruments": instruments}})
}

// UnsubscribeHMR removes instruments from the active hmr subscription.
func (ws *WSClient) UnsubscribeHMR(ctx context.Context, id string, instruments []string) error {
	return ws.Send(ctx, unsubscribeCommand{ID: id, Unsubscribe: map[string]any{"event": "hmr", "instruments": instruments}})
}
