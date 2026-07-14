package wsclient

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// wsServe starts a one-shot raw-TCP WebSocket server: it completes the handshake,
// then hands the connection to write for the test to push frames. It returns the
// http:// URL to dial.
func wsServe(t *testing.T, write func(c net.Conn)) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		br := bufio.NewReader(conn)
		key := ""
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				conn.Close()
				return
			}
			if strings.HasPrefix(strings.ToLower(line), "sec-websocket-key:") {
				key = strings.TrimSpace(line[len("sec-websocket-key:"):])
			}
			if line == "\r\n" {
				break
			}
		}
		h := sha1.New()
		io.WriteString(h, key+wsGUID)
		accept := base64.StdEncoding.EncodeToString(h.Sum(nil))
		io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+accept+"\r\n\r\n")
		write(conn)
	}()
	return "http://" + ln.Addr().String()
}

// srvFrame writes an unmasked server frame (server→client frames are never masked).
func srvFrame(c net.Conn, fin bool, opcode byte, payload []byte) {
	b0 := opcode
	if fin {
		b0 |= 0x80
	}
	header := []byte{b0}
	n := len(payload)
	switch {
	case n <= 125:
		header = append(header, byte(n))
	case n <= 0xFFFF:
		header = append(header, 126, byte(n>>8), byte(n))
	default:
		header = append(header, 127, 0, 0, 0, 0, byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	}
	c.Write(header)
	c.Write(payload)
}

func dial(t *testing.T, url string) *Conn {
	t.Helper()
	conn, err := Dial(newCtx(t), url, http.Header{"X-Qeet-Api-Key": {"k"}})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func TestReadTextMessage(t *testing.T) {
	url := wsServe(t, func(c net.Conn) {
		srvFrame(c, true, opText, []byte(`{"level":"error"}`))
		time.Sleep(50 * time.Millisecond)
	})
	msg, err := dial(t, url).ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	if string(msg) != `{"level":"error"}` {
		t.Fatalf("msg = %q", msg)
	}
}

func TestPingIsAnsweredThenTextDelivered(t *testing.T) {
	url := wsServe(t, func(c net.Conn) {
		srvFrame(c, true, opPing, []byte("hb"))
		srvFrame(c, true, opText, []byte("after-ping"))
		time.Sleep(50 * time.Millisecond)
	})
	msg, err := dial(t, url).ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	if string(msg) != "after-ping" {
		t.Fatalf("msg = %q, want after-ping", msg)
	}
}

func TestFragmentedMessageReassembled(t *testing.T) {
	url := wsServe(t, func(c net.Conn) {
		srvFrame(c, false, opText, []byte("foo"))
		srvFrame(c, true, opContinuation, []byte("bar"))
		time.Sleep(50 * time.Millisecond)
	})
	msg, err := dial(t, url).ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	if string(msg) != "foobar" {
		t.Fatalf("msg = %q, want foobar", msg)
	}
}

func TestServerCloseReturnsEOF(t *testing.T) {
	url := wsServe(t, func(c net.Conn) {
		srvFrame(c, true, opClose, nil)
		time.Sleep(50 * time.Millisecond)
	})
	_, err := dial(t, url).ReadMessage()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("err = %v, want io.EOF", err)
	}
}

func TestDialRejectsBadURL(t *testing.T) {
	if _, err := Dial(newCtx(t), "ftp://nope", nil); err == nil {
		t.Fatal("expected error for unsupported scheme")
	}
}
