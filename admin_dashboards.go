package qeetlogs

import (
	"context"
	"net/url"
	"strconv"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// DashboardsService manages dashboards and their public share tokens (logs:admin).
type DashboardsService struct{ t *transport.Transport }

// Create adds a dashboard.
func (s *DashboardsService) Create(ctx context.Context, in Dashboard) (*Dashboard, error) {
	var out Dashboard
	err := s.t.Post(ctx, "/v1/admin/dashboards", in, &out)
	return &out, err
}

// List returns the tenant's dashboards.
func (s *DashboardsService) List(ctx context.Context) ([]Dashboard, error) {
	var out struct {
		Dashboards []Dashboard `json:"dashboards"`
	}
	err := s.t.Get(ctx, "/v1/admin/dashboards", transport.RequestOptions{}, &out)
	return out.Dashboards, err
}

// Get returns one dashboard by id.
func (s *DashboardsService) Get(ctx context.Context, id string) (*Dashboard, error) {
	var out Dashboard
	err := s.t.Get(ctx, "/v1/admin/dashboards/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// Update replaces a dashboard.
func (s *DashboardsService) Update(ctx context.Context, id string, in Dashboard) (*Dashboard, error) {
	var out Dashboard
	err := s.t.Put(ctx, "/v1/admin/dashboards/"+url.PathEscape(id), in, &out)
	return &out, err
}

// Delete removes a dashboard by id.
func (s *DashboardsService) Delete(ctx context.Context, id string) error {
	return s.t.Delete(ctx, "/v1/admin/dashboards/"+url.PathEscape(id), nil)
}

// Share mints (or returns the existing) public share token for a dashboard. The
// public URL is /shared/dashboards/{token} — read it with client.Shared.
func (s *DashboardsService) Share(ctx context.Context, id string) (*ShareResult, error) {
	var out ShareResult
	err := s.t.Post(ctx, "/v1/admin/dashboards/"+url.PathEscape(id)+"/share", nil, &out)
	return &out, err
}

// Suggested returns ranked, ready-to-save dashboard suggestions derived from the
// tenant's activity over the trailing window (seconds). Pass 0 for the server
// default (3600s). Nothing is persisted — save one by passing it to Create.
func (s *DashboardsService) Suggested(ctx context.Context, windowSeconds int) (*SuggestedDashboards, error) {
	q := url.Values{}
	if windowSeconds > 0 {
		q.Set("window", strconv.Itoa(windowSeconds))
	}
	var out SuggestedDashboards
	err := s.t.Get(ctx, "/v1/admin/dashboards/suggested", transport.RequestOptions{Query: q}, &out)
	return &out, err
}
