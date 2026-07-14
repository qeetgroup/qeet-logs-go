package qeetlogs

import (
	"context"
	"net/url"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// SavedSearchesService manages stored LogQL++ searches (requires logs:admin).
type SavedSearchesService struct{ t *transport.Transport }

// Create adds a saved search.
func (s *SavedSearchesService) Create(ctx context.Context, in SavedSearch) (*SavedSearch, error) {
	var out SavedSearch
	err := s.t.Post(ctx, "/v1/admin/saved-searches", in, &out)
	return &out, err
}

// List returns the tenant's saved searches.
func (s *SavedSearchesService) List(ctx context.Context) ([]SavedSearch, error) {
	var out struct {
		Searches []SavedSearch `json:"searches"`
	}
	err := s.t.Get(ctx, "/v1/admin/saved-searches", transport.RequestOptions{}, &out)
	return out.Searches, err
}

// Delete removes a saved search by id.
func (s *SavedSearchesService) Delete(ctx context.Context, id string) error {
	return s.t.Delete(ctx, "/v1/admin/saved-searches/"+url.PathEscape(id), nil)
}
