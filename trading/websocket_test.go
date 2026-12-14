package trading_test

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/doko89/exness-go/trading"
)

const testGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func readClientFrame(t *testing.T, br *bufio.Reader) []byte {
	t.Helper()
	var head [2]byte
	if _, err := io.ReadFull(br, head[:]); err != nil {
		t.Fatalf("read frame head: %v", err)
	}
	length := uint64(head[1] & 0x7F)
	switch length {
	case 126:
		var b [2]byte
		_, _ = io.ReadFull(br, b[:])
		length = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		_, _ = io.ReadFull(br, b[:])
		length = binary.BigEndian.Uint64(b[:])
	}
	var mask [4]byte
	if head[1]&0x80 != 0 {
		_, _ = io.ReadFull(br, mask[:])
	}
	payload := make([]byte, length)
	_, _ = io.ReadFull(br, payload)
	for i := range payload {
		payload[i] ^= mask[i%4]
	}
	return payload
}

func writeServerText(t *testing.T, conn net.Conn, payload string) {
	t.Helper()
	var hdr []byte
	hdr = append(hdr, 0x81)
	l := len(payload)
	switch {
	case l < 126:
		hdr = append(hdr, byte(l))
	case l < 65536:
		hdr = append(hdr, 126, byte(l>>8), byte(l))
	default:
		t.Fatalf("payload too large for test helper")
	}
	_, _ = conn.Write(hdr)
	_, _ = io.WriteString(conn, payload)
}

func TestWebSocketEventsRoundTrip(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	type serverResult struct {
		requestLine string
		subMsg      string
		authHeaders bool
	}
	resultCh := make(chan serverResult, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		reqLine, _ := br.ReadString('\n')
		var key string
		authOK := false
		for {
			line, err := br.ReadString('\n')
			if err != nil || line == "\r\n" {
				break
			}
			lower := strings.ToLower(line)
			if strings.HasPrefix(lower, "sec-websocket-key:") {
				key = strings.TrimSpace(line[len("sec-websocket-key:"):])
			}
			if strings.HasPrefix(lower, "exn-") {
				authOK = true
			}
		}
		sum := sha1.Sum([]byte(key + testGUID))
		io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+base64.StdEncoding.EncodeToString(sum[:])+"\r\n\r\n")
		sub := readClientFrame(t, br)
		writeServerText(t, conn, `{"event_type":"trading_state_snapshot","payload":{"orders":[],"positions":[],"account_state":{"balance":"1.00","equity":"1.00","used_margin":"0.00"}}}`)
		resultCh <- serverResult{requestLine: strings.TrimSpace(reqLine), subMsg: string(sub), authHeaders: authOK}
	}()

	c := testClient(t, "http://"+ln.Addr().String())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ws, err := c.DialEvents(ctx, "123456")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if err := ws.SubscribeTransactions(ctx, "sub-1"); err != nil {
		t.Fatal(err)
	}
	msg, err := ws.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(msg), "trading_state_snapshot") {
		t.Fatalf("msg = %s", msg)
	}
	res := <-resultCh
	if !strings.Contains(res.requestLine, "GET /v1/server-events/accounts/123456/ws/events") {
		t.Errorf("request line = %q", res.requestLine)
	}
	if !res.authHeaders {
		t.Error("handshake must carry EXN-* signing headers")
	}
	if !strings.Contains(res.subMsg, `"event":"transactions"`) || !strings.Contains(res.subMsg, `"sub-1"`) {
		t.Errorf("subscribe frame = %s", res.subMsg)
	}
	var _ trading.WSClient
}
