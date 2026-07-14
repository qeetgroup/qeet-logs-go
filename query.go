package qeetlogs

import (
	"context"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// QueryService runs LogQL++ queries against stored logs, metrics, traces,
// auth_events, and change_events. Requires the logs:read (or logs:query) scope.
type QueryService struct{ t *transport.Transport }

// Query runs a LogQL++ statement and returns the JSON result (columns/count/rows).
func (s *QueryService) Query(ctx context.Context, params QueryParams) (*QueryResult, error) {
	var out QueryResult
	err := s.t.Get(ctx, "/v1/query", transport.RequestOptions{Query: params.values()}, &out)
	return &out, err
}

// CSV runs a query and returns the raw CSV bytes (?format=csv).
func (s *QueryService) CSV(ctx context.Context, params QueryParams) ([]byte, error) {
	q := params.values()
	q.Set("format", "csv")
	var out []byte
	err := s.t.Get(ctx, "/v1/query", transport.RequestOptions{Query: q}, &out)
	return out, err
}

// NDJSON runs a query and returns the raw newline-delimited JSON bytes
// (?format=ndjson) — one row object per line.
func (s *QueryService) NDJSON(ctx context.Context, params QueryParams) ([]byte, error) {
	q := params.values()
	q.Set("format", "ndjson")
	var out []byte
	err := s.t.Get(ctx, "/v1/query", transport.RequestOptions{Query: q}, &out)
	return out, err
}

// NL translates a free-text question into LogQL++ via Claude (POST /v1/query/nl).
// The returned query is inspectable/editable before you run it with Query. Returns
// a 501 error when the server has no ANTHROPIC_API_KEY configured.
func (s *QueryService) NL(ctx context.Context, question string) (*NLQueryResult, error) {
	var out NLQueryResult
	err := s.t.Post(ctx, "/v1/query/nl", map[string]string{"query": question}, &out)
	return &out, err
}

// AuthEvents returns the tenant's Qeet ID auth-event stream (GET /v1/auth-events),
// in the same columns/count/rows shape as Query.
func (s *QueryService) AuthEvents(ctx context.Context) (*QueryResult, error) {
	var out QueryResult
	err := s.t.Get(ctx, "/v1/auth-events", transport.RequestOptions{}, &out)
	return &out, err
}
