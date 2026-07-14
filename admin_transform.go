package qeetlogs

import (
	"context"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// TransformService reads and upserts the tenant's remap/transform program
// (requires logs:admin). The program runs pre-storage on every event.
type TransformService struct{ t *transport.Transport }

// Get returns the current transform program.
func (s *TransformService) Get(ctx context.Context) (*TransformProgram, error) {
	var out TransformProgram
	err := s.t.Get(ctx, "/v1/admin/transform", transport.RequestOptions{}, &out)
	return &out, err
}

// Upsert replaces the transform program.
func (s *TransformService) Upsert(ctx context.Context, in TransformProgram) (*TransformProgram, error) {
	var out TransformProgram
	err := s.t.Put(ctx, "/v1/admin/transform", in, &out)
	return &out, err
}
