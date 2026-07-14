// Package wsclient is a minimal read-oriented RFC 6455 WebSocket client built on
// the standard library only (net, crypto/tls, crypto/rand, crypto/sha1). It exists
// so the SDK can consume the Qeet Logs live-tail stream without pulling in a
// third-party WebSocket dependency — preserving the zero-dependency guarantee.
//
// It performs the client handshake, reads server text/binary messages (handling
// fragmentation), transparently answers pings, and honours close frames. It sends
// only masked control/close frames, per the spec's client-masking requirement.
package wsclient

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// opcodes
const (
	opContinuation = 0x0
	opText         = 0x1
	opBinary       = 0x2
	opClose        = 0x8
	opPing         = 0x9
	opPong         = 0xA
)

// Conn is an established WebSocket connection.
type Conn struct {
	conn net.Conn
	br   *bufio.Reader
}

// Dial opens a WebSocket connection to rawURL (http/https or ws/wss) and performs
// the upgrade handshake, sending the supplied headers (e.g. X-Qeet-Api-Key) on the
// upgrade request. The context bounds the TCP/TLS dial.
func Dial(ctx context.Context, rawURL string, header http.Header) (*Conn, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("wsclient: parse url: %w", err)
	}

	secure := false
	switch u.Scheme {
	case "https", "wss":
		secure = true
	case "http", "ws":
		secure = false
	default:
		return nil, fmt.Errorf("wsclient: unsupported scheme %q", u.Scheme)
	}

	host := u.Host
	if u.Port() == "" {
		if secure {
			host = net.JoinHostPort(u.Hostname(), "443")
		} else {
			host = net.JoinHostPort(u.Hostname(), "80")
		}
	}

	var conn net.Conn
	d := &net.Dialer{}
	rawConn, err := d.DialContext(ctx, "tcp", host)
	if err != nil {
		return nil, fmt.Errorf("wsclient: dial: %w", err)
	}
	if secure {
		tlsConn := tls.Client(rawConn, &tls.Config{ServerName: u.Hostname()})
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			rawConn.Close()
			return nil, fmt.Errorf("wsclient: tls handshake: %w", err)
		}
		conn = tlsConn
	} else {
		conn = rawConn
	}

	// Build the upgrade request.
	keyRaw := make([]byte, 16)
	if _, err := rand.Read(keyRaw); err != nil {
		conn.Close()
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString(keyRaw)

	requestURI := u.RequestURI()
	var b strings.Builder
	fmt.Fprintf(&b, "GET %s HTTP/1.1\r\n", requestURI)
	fmt.Fprintf(&b, "Host: %s\r\n", u.Host)
	b.WriteString("Upgrade: websocket\r\n")
	b.WriteString("Connection: Upgrade\r\n")
	fmt.Fprintf(&b, "Sec-WebSocket-Key: %s\r\n", key)
	b.WriteString("Sec-WebSocket-Version: 13\r\n")
	for k, vv := range header {
		for _, v := range vv {
			fmt.Fprintf(&b, "%s: %s\r\n", k, v)
		}
	}
	b.WriteString("\r\n")
	if _, err := io.WriteString(conn, b.String()); err != nil {
		conn.Close()
		return nil, fmt.Errorf("wsclient: write upgrade: %w", err)
	}

	// Parse the handshake response by hand (not http.ReadResponse) so that frame
	// bytes buffered right after the 101 stay readable from the same bufio.Reader.
	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("wsclient: read upgrade response: %w", err)
	}
	if !strings.Contains(statusLine, " 101 ") {
		conn.Close()
		return nil, fmt.Errorf("wsclient: upgrade failed: %s", strings.TrimSpace(statusLine))
	}
	accept := ""
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("wsclient: read upgrade headers: %w", err)
		}
		if line == "\r\n" || line == "\n" {
			break
		}
		if i := strings.IndexByte(line, ':'); i > 0 {
			if strings.EqualFold(strings.TrimSpace(line[:i]), "Sec-WebSocket-Accept") {
				accept = strings.TrimSpace(line[i+1:])
			}
		}
	}
	if accept != acceptKey(key) {
		conn.Close()
		return nil, fmt.Errorf("wsclient: bad Sec-WebSocket-Accept")
	}

	return &Conn{conn: conn, br: br}, nil
}

func acceptKey(key string) string {
	h := sha1.New()
	io.WriteString(h, key+wsGUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// ReadMessage returns the next complete text or binary message, transparently
// answering pings and reassembling fragmented messages. It returns io.EOF when the
// peer sends a close frame.
func (c *Conn) ReadMessage() ([]byte, error) {
	var msg []byte
	var assembling bool
	for {
		fin, opcode, payload, err := c.readFrame()
		if err != nil {
			return nil, err
		}
		switch opcode {
		case opText, opBinary:
			msg = payload
			assembling = true
		case opContinuation:
			if !assembling {
				return nil, fmt.Errorf("wsclient: unexpected continuation frame")
			}
			msg = append(msg, payload...)
		case opPing:
			if err := c.writeFrame(opPong, payload); err != nil {
				return nil, err
			}
			continue
		case opPong:
			continue
		case opClose:
			_ = c.writeFrame(opClose, nil)
			return nil, io.EOF
		default:
			return nil, fmt.Errorf("wsclient: unknown opcode 0x%x", opcode)
		}
		if fin {
			return msg, nil
		}
	}
}

// readFrame reads one WebSocket frame. Server→client frames are unmasked, but a
// mask is tolerated defensively.
func (c *Conn) readFrame() (fin bool, opcode byte, payload []byte, err error) {
	var h [2]byte
	if _, err = io.ReadFull(c.br, h[:]); err != nil {
		return
	}
	fin = h[0]&0x80 != 0
	opcode = h[0] & 0x0f
	masked := h[1]&0x80 != 0
	length := uint64(h[1] & 0x7f)
	switch length {
	case 126:
		var ext [2]byte
		if _, err = io.ReadFull(c.br, ext[:]); err != nil {
			return
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err = io.ReadFull(c.br, ext[:]); err != nil {
			return
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	var maskKey [4]byte
	if masked {
		if _, err = io.ReadFull(c.br, maskKey[:]); err != nil {
			return
		}
	}
	payload = make([]byte, length)
	if _, err = io.ReadFull(c.br, payload); err != nil {
		return
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return fin, opcode, payload, nil
}

// writeFrame writes a single masked client frame (per RFC 6455 §5.3 clients must
// mask). Used for pong and close only.
func (c *Conn) writeFrame(opcode byte, payload []byte) error {
	var maskKey [4]byte
	if _, err := rand.Read(maskKey[:]); err != nil {
		return err
	}
	header := []byte{0x80 | opcode}
	n := len(payload)
	switch {
	case n <= 125:
		header = append(header, 0x80|byte(n))
	case n <= 0xFFFF:
		header = append(header, 0x80|126, byte(n>>8), byte(n))
	default:
		ext := make([]byte, 8)
		binary.BigEndian.PutUint64(ext, uint64(n))
		header = append(append(header, 0x80|127), ext...)
	}
	header = append(header, maskKey[:]...)
	masked := make([]byte, n)
	for i := 0; i < n; i++ {
		masked[i] = payload[i] ^ maskKey[i%4]
	}
	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(masked); err != nil {
			return err
		}
	}
	return nil
}

// Close sends a close frame (best effort) and closes the underlying connection.
func (c *Conn) Close() error {
	_ = c.writeFrame(opClose, nil)
	return c.conn.Close()
}
