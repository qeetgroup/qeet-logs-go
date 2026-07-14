package qeetlogs

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// PromQLService is the Prometheus-HTTP-API-compatible query surface over the
// metrics store (a Grafana Prometheus data source works unchanged). Requires the
// logs:read scope.
type PromQLService struct{ t *transport.Transport }

// PromResult is the Prometheus HTTP API envelope. Data is left as raw JSON — its
// shape depends on the result type (vector, matrix, scalar); unmarshal it yourself.
type PromResult struct {
	Status    string          `json:"status"` // success|error
	Data      json.RawMessage `json:"data,omitempty"`
	ErrorType string          `json:"errorType,omitempty"`
	Error     string          `json:"error,omitempty"`
	Warnings  []string        `json:"warnings,omitempty"`
}

// PromInstantParams controls an instant query.
type PromInstantParams struct {
	Query string
	Time  string // RFC 3339 or Unix timestamp; optional (defaults to now)
}

// PromRangeParams controls a range query.
type PromRangeParams struct {
	Query string
	Start string // RFC 3339 or Unix timestamp
	End   string
	Step  string // duration (e.g. "60s") or float seconds
}

// InstantQuery evaluates a PromQL expression at a single instant
// (GET /api/v1/query).
func (s *PromQLService) InstantQuery(ctx context.Context, p PromInstantParams) (*PromResult, error) {
	q := url.Values{}
	q.Set("query", p.Query)
	if p.Time != "" {
		q.Set("time", p.Time)
	}
	var out PromResult
	err := s.t.Get(ctx, "/api/v1/query", transport.RequestOptions{Query: q}, &out)
	return &out, err
}

// RangeQuery evaluates a PromQL expression over a time range
// (GET /api/v1/query_range).
func (s *PromQLService) RangeQuery(ctx context.Context, p PromRangeParams) (*PromResult, error) {
	q := url.Values{}
	q.Set("query", p.Query)
	if p.Start != "" {
		q.Set("start", p.Start)
	}
	if p.End != "" {
		q.Set("end", p.End)
	}
	if p.Step != "" {
		q.Set("step", p.Step)
	}
	var out PromResult
	err := s.t.Get(ctx, "/api/v1/query_range", transport.RequestOptions{Query: q}, &out)
	return &out, err
}
