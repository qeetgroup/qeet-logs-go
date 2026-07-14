package qeetlogs

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// rawTailServer completes a WebSocket handshake and then writes the given text
// frames followed by a close frame. Returns the http:// base URL to point the
// client's BaseURL at.
func rawTailServer(t *testing.T, frames ...string) string {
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
		for _, f := range frames {
			writeText(conn, f)
		}
		conn.Write([]byte{0x88, 0x00}) // close frame
		time.Sleep(30 * time.Millisecond)
		conn.Close()
	}()
	return "http://" + ln.Addr().String()
}

func writeText(c net.Conn, s string) {
	n := len(s)
	header := []byte{0x81} // FIN + text
	if n <= 125 {
		header = append(header, byte(n))
	} else {
		header = append(header, 126, byte(n>>8), byte(n))
	}
	c.Write(header)
	c.Write([]byte(s))
}

func TestTailRejectsNonTailQuery(t *testing.T) {
	c := New(Config{APIKey: "k", BaseURL: "http://127.0.0.1:0"})
	err := c.Tail.Tail(context.Background(), "SELECT * FROM logs", func(map[string]any) error { return nil })
	var e *Error
	if !asError(err, &e) || e.Code != "invalid_query" {
		t.Fatalf("err = %v, want invalid_query", err)
	}
}

func TestTailStreamsRecords(t *testing.T) {
	base := rawTailServer(t,
		`{"service":"api","level":"error","message":"boom"}`,
		`{"service":"api","level":"error","message":"boom2"}`,
	)
	c := New(Config{APIKey: "k", BaseURL: base})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var got []string
	err := c.Tail.Tail(ctx, `TAIL FROM logs WHERE level="error"`, func(rec map[string]any) error {
		got = append(got, rec["message"].(string))
		return nil
	})
	if err != nil {
		t.Fatalf("Tail: %v", err)
	}
	if len(got) != 2 || got[0] != "boom" || got[1] != "boom2" {
		t.Fatalf("records = %v", got)
	}
}
