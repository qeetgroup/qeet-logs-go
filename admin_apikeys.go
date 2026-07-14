package qeetlogs

import (
	"context"
	"net/url"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// APIKeysService manages tenant API keys (requires logs:admin).
type APIKeysService struct{ t *transport.Transport }

// Create issues a new API key; the full key value is returned once, in Key.
func (s *APIKeysService) Create(ctx context.Context, in CreateAPIKeyInput) (*APIKey, error) {
	var out APIKey
	err := s.t.Post(ctx, "/v1/admin/api-keys", in, &out)
	return &out, err
}

// List returns the tenant's API keys (key values redacted).
func (s *APIKeysService) List(ctx context.Context) ([]APIKey, error) {
	var out struct {
		Keys []APIKey `json:"keys"`
	}
	err := s.t.Get(ctx, "/v1/admin/api-keys", transport.RequestOptions{}, &out)
	return out.Keys, err
}

// Revoke revokes an API key by id.
func (s *APIKeysService) Revoke(ctx context.Context, id string) error {
	return s.t.Delete(ctx, "/v1/admin/api-keys/"+url.PathEscape(id), nil)
}
