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

// WSClient is one WebSocket connection to a server-events or ticks stream.
type WSClient struct {
	conn net.Conn
	br   *bufio.Reader
	mu   sync.Mutex // serializes writes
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

func (c *Client) dial(ctx context.Context, path string) (*WSClient, error) {
	base := c.Raw().BaseURL()
	u, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("trading: parse base URL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	host := u.Host
	if !strings.Contains(host, ":") {
		if scheme == "https" || scheme == "wss" {
			host += ":443"
		} else {
			host += ":80"
		}
	}
	var conn net.Conn
	dialer := net.Dialer{}
	if dl, ok := ctx.Deadline(); ok {
		dialer.Timeout = time.Until(dl)
	}
	if scheme == "https" || scheme == "wss" {
		tlsCfg := &tls.Config{ServerName: u.Hostname(), MinVersion: tls.VersionTLS12}
		conn, err = tls.DialWithDialer(&dialer, "tcp", host, tlsCfg)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", host)
	}
	if err != nil {
		return nil, fmt.Errorf("trading: dial websocket: %w", err)
	}
	ws := &WSClient{conn: conn, br: bufio.NewReader(conn)}
	if err := ws.handshake(ctx, c, path); err != nil {
		conn.Close()
		return nil, err
	}
	return ws, nil
}

func (ws *WSClient) handshake(ctx context.Context, c *Client, path string) error {
	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		return err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes[:])
	headers := c.Raw().SignedHeaders("GET", path, nil, "")
	if dl, ok := ctx.Deadline(); ok {
		ws.conn.SetDeadline(dl)
		defer ws.conn.SetDeadline(time.Time{})
	}
	var b strings.Builder
	fmt.Fprintf(&b, "GET %s HTTP/1.1\r\n", path)
	fmt.Fprintf(&b, "Host: %s\r\n", ws.conn.RemoteAddr().String())
	for name, value := range headers {
		fmt.Fprintf(&b, "%s: %s\r\n", name, value)
	}
	fmt.Fprintf(&b, "User-Agent: %s\r\n", c.Raw().UserAgent())
	b.WriteString("Upgrade: websocket\r\nConnection: Upgrade\r\n")
	fmt.Fprintf(&b, "Sec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", key)
	if _, err := io.WriteString(ws.conn, b.String()); err != nil {
		return fmt.Errorf("trading: websocket handshake: %w", err)
	}
	statusLine, err := ws.br.ReadString('\n')
	if err != nil {
		return fmt.Errorf("trading: websocket handshake: %w", err)
	}
	if !strings.Contains(statusLine, "101") {
		return fmt.Errorf("trading: websocket handshake rejected: %s", strings.TrimSpace(statusLine))
	}
	accept := ""
	for {
		line, err := ws.br.ReadString('\n')
		if err != nil {
			return fmt.Errorf("trading: websocket handshake: %w", err)
		}
		if line == "\r\n" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "sec-websocket-accept:") {
			accept = strings.TrimSpace(line[len("sec-websocket-accept:"):])
		}
	}
	sum := sha1.Sum([]byte(key + wsGUID))
	if accept != base64.StdEncoding.EncodeToString(sum[:]) {
		return errors.New("trading: websocket handshake: bad Sec-WebSocket-Accept")
	}
	return nil
}

// Close closes the connection.
func (ws *WSClient) Close() error { return ws.conn.Close() }

// Send writes one JSON text message.
func (ws *WSClient) Send(ctx context.Context, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return ws.sendFrame(0x1, data)
}

// Read returns the next complete message payload. Ping frames are answered
// with pong automatically. Server frames are unmasked per RFC 6455.
func (ws *WSClient) Read(ctx context.Context) (json.RawMessage, error) {
	if dl, ok := ctx.Deadline(); ok {
		ws.conn.SetReadDeadline(dl)
		defer ws.conn.SetReadDeadline(time.Time{})
	}
	var message []byte
	for {
		fin, opcode, payload, err := ws.readFrame()
		if err != nil {
			return nil, err
		}
		switch opcode {
		case 0x9: // ping -> pong
			_ = ws.sendFrame(0xA, payload)
		case 0x8: // close
			return nil, io.EOF
		case 0xA: // pong, ignore
		case 0x1, 0x2, 0x0: // text, binary, continuation
			message = append(message, payload...)
			if fin {
				return json.RawMessage(message), nil
			}
		default:
			return nil, fmt.Errorf("trading: unexpected websocket opcode %d", opcode)
		}
	}
}

func (ws *WSClient) sendFrame(opcode byte, payload []byte) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	var maskKey [4]byte
	if _, err := rand.Read(maskKey[:]); err != nil {
		return err
	}
	var hdr []byte
	hdr = append(hdr, 0x80|opcode) // FIN set, client frames are masked
	l := len(payload)
	switch {
	case l < 126:
		hdr = append(hdr, 0x80|byte(l))
	case l < 65536:
		hdr = append(hdr, 0x80|126, byte(l>>8), byte(l))
	default:
		hdr = append(hdr, 0x80|127)
		var lenBytes [8]byte
		binary.BigEndian.PutUint64(lenBytes[:], uint64(l))
		hdr = append(hdr, lenBytes[:]...)
	}
	hdr = append(hdr, maskKey[:]...)
	masked := make([]byte, l)
	for i, p := range payload {
		masked[i] = p ^ maskKey[i%4]
	}
	if _, err := ws.conn.Write(hdr); err != nil {
		return err
	}
	_, err := ws.conn.Write(masked)
	return err
}

func (ws *WSClient) readFrame() (fin bool, opcode byte, payload []byte, err error) {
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
