package qeetlogs

import (
	"context"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// ErasureService submits and lists DPDP/GDPR data-subject erasure requests
// (requires logs:admin). Mutations run asynchronously in ClickHouse.
type ErasureService struct{ t *transport.Transport }

// Create submits an erasure request (HTTP 202). At least one of UserLinkageKey or
// TimeFrom/TimeTo must be set.
func (s *ErasureService) Create(ctx context.Context, in ErasureInput) (*ErasureRequest, error) {
	var out ErasureRequest
	err := s.t.Post(ctx, "/v1/admin/erasure", in, &out)
	return &out, err
}

// List returns prior erasure requests (most recent first).
func (s *ErasureService) List(ctx context.Context) ([]ErasureRequest, error) {
	var out struct {
		Requests []ErasureRequest `json:"requests"`
	}
	err := s.t.Get(ctx, "/v1/admin/erasure", transport.RequestOptions{}, &out)
	return out.Requests, err
}
