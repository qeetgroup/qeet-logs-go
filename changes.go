package qeetlogs

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// ChangesService records and lists deploy/flag/config/rollback events that feed
// the investigation timeline, RCA, and alert correlation.
type ChangesService struct{ t *transport.Transport }

// ChangeEvent is a typed change record. ID and Timestamp are server-assigned on
// creation. Create requires logs:ingest; List requires logs:read.
type ChangeEvent struct {
	ID          string         `json:"id,omitempty"`
	Kind        string         `json:"kind"` // deploy|flag|config|rollback (required)
	Service     string         `json:"service"`
	Environment string         `json:"environment,omitempty"`
	GitSHA      string         `json:"git_sha,omitempty"`
	DeployID    string         `json:"deploy_id,omitempty"`
	PRNumber    string         `json:"pr_number,omitempty"`
	FlagKey     string         `json:"flag_key,omitempty"`
	ConfigDiff  string         `json:"config_diff,omitempty"`
	Author      string         `json:"author,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	Timestamp   *time.Time     `json:"timestamp,omitempty"`
}

// ChangeCreated is the response to Create.
type ChangeCreated struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Timestamp time.Time `json:"timestamp"`
}

// ListChangesParams filters ListChanges.
type ListChangesParams struct {
	Service string
	Kind    string // deploy|flag|config|rollback
	Since   time.Time
	Limit   int
}

// Create records a change event (POST /v1/changes).
func (s *ChangesService) Create(ctx context.Context, in ChangeEvent) (*ChangeCreated, error) {
	var out ChangeCreated
	err := s.t.Post(ctx, "/v1/changes", in, &out)
	return &out, err
}

// List returns change events (GET /v1/changes).
func (s *ChangesService) List(ctx context.Context, p ListChangesParams) ([]ChangeEvent, error) {
	q := url.Values{}
	if p.Service != "" {
		q.Set("service", p.Service)
	}
	if p.Kind != "" {
		q.Set("kind", p.Kind)
	}
	if !p.Since.IsZero() {
		q.Set("since", p.Since.UTC().Format(time.RFC3339))
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	var out struct {
		Count  int           `json:"count"`
		Events []ChangeEvent `json:"events"`
	}
	err := s.t.Get(ctx, "/v1/changes", transport.RequestOptions{Query: q}, &out)
	return out.Events, err
}
