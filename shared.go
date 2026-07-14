package qeetlogs

import (
	"context"
	"net/url"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// SharedService reads publicly-shared dashboards by token. These endpoints need no
// authentication (the API key header is sent but ignored by the server).
type SharedService struct{ t *transport.Transport }

// GetDashboard reads a shared dashboard by its public token
// (GET /shared/dashboards/{token}).
func (s *SharedService) GetDashboard(ctx context.Context, token string) (*Dashboard, error) {
	var out Dashboard
	err := s.t.Get(ctx, "/shared/dashboards/"+url.PathEscape(token), transport.RequestOptions{}, &out)
	return &out, err
}
