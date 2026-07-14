package qeetlogs

import (
	"context"
	"net/url"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// AlertRulesService manages threshold/absence alert rules (requires logs:admin).
type AlertRulesService struct{ t *transport.Transport }

// Create adds an alert rule.
func (s *AlertRulesService) Create(ctx context.Context, in AlertRule) (*AlertRule, error) {
	var out AlertRule
	err := s.t.Post(ctx, "/v1/admin/alert-rules", in, &out)
	return &out, err
}

// List returns the tenant's alert rules.
func (s *AlertRulesService) List(ctx context.Context) ([]AlertRule, error) {
	var out struct {
		Rules []AlertRule `json:"rules"`
	}
	err := s.t.Get(ctx, "/v1/admin/alert-rules", transport.RequestOptions{}, &out)
	return out.Rules, err
}

// Delete removes an alert rule by id.
func (s *AlertRulesService) Delete(ctx context.Context, id string) error {
	return s.t.Delete(ctx, "/v1/admin/alert-rules/"+url.PathEscape(id), nil)
}
