package qeetlogs

import (
	"context"
	"net/url"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// DLQService inspects and manages dead-lettered ingest events (requires logs:admin).
type DLQService struct{ t *transport.Transport }

// DLQPage is a page of dead-lettered events plus the total count.
type DLQPage struct {
	Events []DLQEvent `json:"events"`
	Total  int        `json:"total"`
}

// List returns dead-lettered events.
func (s *DLQService) List(ctx context.Context) (*DLQPage, error) {
	var out DLQPage
	err := s.t.Get(ctx, "/v1/admin/dlq", transport.RequestOptions{}, &out)
	return &out, err
}

// Replay re-submits a dead-lettered event for processing.
func (s *DLQService) Replay(ctx context.Context, id string) error {
	return s.t.Post(ctx, "/v1/admin/dlq/"+url.PathEscape(id)+"/replay", nil, nil)
}

// Drop permanently discards a dead-lettered event.
func (s *DLQService) Drop(ctx context.Context, id string) error {
	return s.t.Delete(ctx, "/v1/admin/dlq/"+url.PathEscape(id), nil)
}
