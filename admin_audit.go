package qeetlogs

import (
	"context"
	"net/url"
	"strconv"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// AuditService reads the tenant's tamper-evident audit log (requires logs:admin).
type AuditService struct{ t *transport.Transport }

// ListAuditParams filters the audit log.
type ListAuditParams struct {
	Limit int
}

// List returns audit entries (most recent first).
func (s *AuditService) List(ctx context.Context, p ListAuditParams) ([]AuditEntry, error) {
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	var out struct {
		Entries []AuditEntry `json:"entries"`
	}
	err := s.t.Get(ctx, "/v1/admin/audit", transport.RequestOptions{Query: q}, &out)
	return out.Entries, err
}
