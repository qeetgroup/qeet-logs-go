package qeetlogs

import (
	"context"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// QuotaService reports tenant usage (requires logs:admin).
type QuotaService struct{ t *transport.Transport }

// Usage returns the calendar-month event count and estimated bytes stored.
func (s *QuotaService) Usage(ctx context.Context) (*QuotaUsage, error) {
	var out QuotaUsage
	err := s.t.Get(ctx, "/v1/admin/quota/usage", transport.RequestOptions{}, &out)
	return &out, err
}
