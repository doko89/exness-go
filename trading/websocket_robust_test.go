package trading_test

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/doko89/exness-go/trading"
)

// fakeWSServer accepts one connection, completes the handshake (or rejects it
// when reject is non-empty) and then runs handle with the raw connection.
func fakeWSServer(t *testing.T, reject string, handle func(req *http.Request, conn net.Conn, br *bufio.Reader)) (addr string, done <-chan struct{}) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	ch := make(chan struct{})
	go func() {
		defer close(ch)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		req, err := http.ReadRequest(br)
		if err != nil {
			return
		}
		if reject != "" {
			io.WriteString(conn, reject)
			return
		}
		sum := sha1.Sum([]byte(req.Header.Get("Sec-WebSocket-Key") + testGUID))
		io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+
			base64.StdEncoding.EncodeToString(sum[:])+"\r\n\r\n")
		if handle != nil {
			handle(req, conn, br)
		}
	}()
	return ln.Addr().String(), ch
}

func writeServerFrame(conn net.Conn, fin bool, opcode byte, payload []byte) {
	b0 := opcode
	if fin {
		b0 |= 0x80
	}
	hdr := []byte{b0}
	switch l := len(payload); {
	case l < 126:
		hdr = append(hdr, byte(l))
	case l < 65536:
		hdr = append(hdr, 126, byte(l>>8), byte(l))
	default:
		hdr = append(hdr, 127, 0, 0, 0, 0, byte(l>>24), byte(l>>16), byte(l>>8), byte(l))
	}
	conn.Write(append(hdr, payload...))
}

// readClientFrameOp reads one masked client frame and returns its opcode.
func readClientFrameOp(t *testing.T, br *bufio.Reader) (byte, []byte) {
	t.Helper()
	b, err := br.Peek(1)
	if err != nil {
		t.Errorf("peek client frame: %v", err)
		return 0, nil
	}
	op := b[0] & 0x0F
	return op, readClientFrame(t, br)
}

func ctx5s(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestWebSocketHostHeaderAndPathPrefix(t *testing.T) {
	type seen struct{ host, path, signedPath string }
	seenCh := make(chan seen, 1)
	addr, _ := fakeWSServer(t, "", func(req *http.Request, conn net.Conn, br *bufio.Reader) {
		raw, _ := base64.RawURLEncoding.DecodeString(req.Header.Get("EXN-DATA"))
		var payload struct {
			Path string `json:"path"`
		}
		_ = json.Unmarshal(raw, &payload)
		seenCh <- seen{req.Host, req.URL.RequestURI(), payload.Path}
	})
	_, port, _ := net.SplitHostPort(addr)
	c := testClient(t, "http://localhost:"+port+"/gw/")
	ws, err := c.DialEvents(ctx5s(t), "42")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	got := <-seenCh
	if got.host != "localhost:"+port {
		t.Errorf("Host = %q, want the base URL host localhost:%s (not the dialed IP)", got.host, port)
	}
	const want = "/gw/v1/server-events/accounts/42/ws/events"
	if got.path != want || got.signedPath != want {
		t.Errorf("request target = %q, signed path = %q, want %q for both", got.path, got.signedPath, want)
	}
}

func TestWebSocketRejectedHandshakeIncludesStatusAndBody(t *testing.T) {
	addr, _ := fakeWSServer(t, "HTTP/1.1 401 Unauthorized\r\nContent-Length: 46\r\n\r\n"+
		`{"code":1001,"error_message":"AUTH_INVALID_S"}`, nil)
	c := testClient(t, "http://"+addr)
	_, err := c.DialTicks(ctx5s(t), "1")
	if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "AUTH_INVALID_S") {
		t.Fatalf("err = %v, want 401 with body", err)
	}
}

func TestWebSocketMessageSizeLimit(t *testing.T) {
	addr, _ := fakeWSServer(t, "", func(_ *http.Request, conn net.Conn, _ *bufio.Reader) {
		writeServerFrame(conn, false, 0x1, []byte("123456"))
		writeServerFrame(conn, true, 0x0, []byte("789012")) // 12 bytes total
		time.Sleep(200 * time.Millisecond)
	})
	ws, err := testClient(t, "http://"+addr).DialEvents(ctx5s(t), "1")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ws.SetMaxMessageSize(10)
	if _, err := ws.Read(ctx5s(t)); !errors.Is(err, trading.ErrMessageTooLarge) {
		t.Fatalf("err = %v, want ErrMessageTooLarge", err)
	}
	if _, err := ws.Read(ctx5s(t)); !errors.Is(err, trading.ErrMessageTooLarge) {
		t.Fatalf("second Read err = %v, want the sticky ErrMessageTooLarge", err)
	}
}

func TestWebSocketHugeFrameHeaderDoesNotAllocate(t *testing.T) {
	addr, _ := fakeWSServer(t, "", func(_ *http.Request, conn net.Conn, _ *bufio.Reader) {
		// 2^62-byte length: must be rejected before any allocation.
		conn.Write([]byte{0x81, 127, 0x40, 0, 0, 0, 0, 0, 0, 0})
		time.Sleep(200 * time.Millisecond)
	})
	ws, err := testClient(t, "http://"+addr).DialEvents(ctx5s(t), "1")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if _, err := ws.Read(ctx5s(t)); !errors.Is(err, trading.ErrMessageTooLarge) {
		t.Fatalf("err = %v, want ErrMessageTooLarge", err)
	}
}

func TestWebSocketReadHonoursCancellation(t *testing.T) {
	addr, _ := fakeWSServer(t, "", func(_ *http.Request, _ net.Conn, _ *bufio.Reader) {
		time.Sleep(3 * time.Second) // never sends anything
	})
	ws, err := testClient(t, "http://"+addr).DialEvents(ctx5s(t), "1")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ctx, cancel := context.WithCancel(context.Background()) // no deadline
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()
	_, err = ws.Read(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("Read took %v after cancel", time.Since(start))
	}
}

func TestWebSocketFragmentedMessageWithInterleavedPing(t *testing.T) {
	pongCh := make(chan string, 1)
	addr, _ := fakeWSServer(t, "", func(_ *http.Request, conn net.Conn, br *bufio.Reader) {
		writeServerFrame(conn, false, 0x1, []byte(`{"a":`))
		writeServerFrame(conn, true, 0x9, []byte("hb"))
		writeServerFrame(conn, true, 0x0, []byte(`1}`))
		op, payload := readClientFrameOp(t, br)
		pongCh <- fmt.Sprintf("%d:%s", op, payload)
	})
	ws, err := testClient(t, "http://"+addr).DialEvents(ctx5s(t), "1")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	msg, err := ws.Read(ctx5s(t))
	if err != nil || string(msg) != `{"a":1}` {
		t.Fatalf("msg = %q, err = %v", msg, err)
	}
	if got := <-pongCh; got != "10:hb" {
		t.Errorf("pong frame = %q, want opcode 10 echoing the ping payload", got)
	}
}

func TestWebSocketCloseFrameIsEchoed(t *testing.T) {
	closeCh := make(chan []byte, 1)
	addr, _ := fakeWSServer(t, "", func(_ *http.Request, conn net.Conn, br *bufio.Reader) {
		writeServerFrame(conn, true, 0x8, []byte{0x03, 0xE9, 'b', 'y', 'e'}) // 1001 going away
		op, payload := readClientFrameOp(t, br)
		if op != 0x8 {
			t.Errorf("client replied with opcode %d, want close", op)
		}
		closeCh <- payload
	})
	ws, err := testClient(t, "http://"+addr).DialEvents(ctx5s(t), "1")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if _, err := ws.Read(ctx5s(t)); !errors.Is(err, io.EOF) {
		t.Fatalf("err = %v, want io.EOF", err)
	}
	if got := <-closeCh; string(got) != "\x03\xE9" {
		t.Errorf("close reply payload = %x, want 03e9", got)
	}
	if err := ws.SubscribeTransactions(ctx5s(t), "x"); err == nil {
		t.Error("Send after the close handshake must fail")
	}
}

func TestWebSocketCloseSendsNormalClosure(t *testing.T) {
	closeCh := make(chan []byte, 1)
	addr, done := fakeWSServer(t, "", func(_ *http.Request, _ net.Conn, br *bufio.Reader) {
		op, payload := readClientFrameOp(t, br)
		if op == 0x8 {
			closeCh <- payload
		}
	})
	ws, err := testClient(t, "http://"+addr).DialEvents(ctx5s(t), "1")
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.Close(); err != nil {
		t.Fatal(err)
	}
	_ = ws.Close() // idempotent
	<-done
	select {
	case got := <-closeCh:
		if string(got) != "\x03\xE8" {
			t.Errorf("close payload = %x, want 03e8", got)
		}
	default:
		t.Error("Close did not send a close frame")
	}
}
