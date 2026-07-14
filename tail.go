package qeetlogs

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
	"github.com/qeetgroup/qeet-logs-go/internal/wsclient"
)

// TailService streams matching log records in real time over a WebSocket
// (GET /v1/query/tail). Requires the logs:read (or logs:query) scope.
type TailService struct{ t *transport.Transport }

// Tail opens the live-tail WebSocket for a `TAIL FROM logs [WHERE …]` LogQL++
// statement and invokes onRecord for every matching record (decoded as a generic
// map) until the context is cancelled, the server closes the stream, or onRecord
// returns an error. Context cancellation returns a nil error.
func (s *TailService) Tail(ctx context.Context, tailQuery string, onRecord func(record map[string]any) error) error {
	if !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(tailQuery)), "TAIL") {
		return &Error{Code: "invalid_query", Message: `tail requires a "TAIL FROM logs [WHERE …]" statement`}
	}

	endpoint := s.t.BaseURL() + "/v1/query/tail?q=" + url.QueryEscape(tailQuery)

	header := http.Header{}
	if tok := s.t.BearerToken(); tok != "" {
		header.Set("Authorization", "Bearer "+tok)
	} else {
		header.Set("X-Qeet-Api-Key", s.t.APIKey())
	}

	conn, err := wsclient.Dial(ctx, endpoint, header)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Cancel the blocking read when the caller's context is done.
	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	for {
		msg, err := conn.ReadMessage()
		if err != nil {
			if errors.Is(err, io.EOF) || ctx.Err() != nil {
				return nil
			}
			return &Error{Code: "tail_stream", Message: err.Error()}
		}
		var record map[string]any
		if json.Unmarshal(msg, &record) != nil {
			continue // skip malformed frames
		}
		if err := onRecord(record); err != nil {
			return err
		}
	}
}
