package qeetlogs

import (
	"context"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// RetentionService reads and updates the tenant's retention config (logs:admin).
type RetentionService struct{ t *transport.Transport }

// Get returns the current retention config.
func (s *RetentionService) Get(ctx context.Context) (*RetentionConfig, error) {
	var out RetentionConfig
	err := s.t.Get(ctx, "/v1/admin/retention", transport.RequestOptions{}, &out)
	return &out, err
}

// Update sets the retention config (retention days + PII masking).
func (s *RetentionService) Update(ctx context.Context, in RetentionConfig) (*RetentionConfig, error) {
	var out RetentionConfig
	err := s.t.Put(ctx, "/v1/admin/retention", in, &out)
	return &out, err
}
