package qeetlogs

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// InvestigationService groups the correlation-first read endpoints: service
// topology, cross-signal timeline, incident feed, root-cause analysis, and
// dashboard overlay markers. All require the logs:read scope.
type InvestigationService struct{ t *transport.Transport }

// ── models ─────────────────────────────────────────────────────────────────

type TopologyNode struct {
	Service    string `json:"service"`
	CallCount  int64  `json:"call_count"`
	ErrorCount int64  `json:"error_count"`
	Coverage   string `json:"coverage"` // full|traces-only|logs-only
}

type TopologyEdge struct {
	Caller     string  `json:"caller"`
	Callee     string  `json:"callee"`
	CallCount  int64   `json:"call_count"`
	ErrorCount int64   `json:"error_count"`
	P95Ms      float64 `json:"p95_ms"`
}

type TopologyGraph struct {
	Nodes       []TopologyNode `json:"nodes"`
	Edges       []TopologyEdge `json:"edges"`
	Focus       string         `json:"focus,omitempty"`
	BlastRadius []string       `json:"blast_radius,omitempty"`
}

type TimelineEvent struct {
	Kind       string    `json:"kind"` // log|span|deploy
	Timestamp  time.Time `json:"timestamp"`
	Service    string    `json:"service"`
	Level      string    `json:"level,omitempty"`
	Message    string    `json:"message,omitempty"`
	TraceID    string    `json:"trace_id,omitempty"`
	SpanID     string    `json:"span_id,omitempty"`
	DurationMs float64   `json:"duration_ms,omitempty"`
	StatusCode string    `json:"status_code,omitempty"`
	DeployID   string    `json:"deploy_id,omitempty"`
	GitSHA     string    `json:"git_sha,omitempty"`
}

type Incident struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	Fingerprint     string     `json:"fingerprint"`
	Title           string     `json:"title"`
	Service         string     `json:"service"`
	Severity        string     `json:"severity"` // low|medium|high|critical
	Confidence      float64    `json:"confidence"`
	Status          string     `json:"status"` // open|resolved
	SignalCount     int        `json:"signal_count"`
	Paged           bool       `json:"paged"`
	DeployID        *string    `json:"deploy_id"`
	CorrelatedRules []string   `json:"correlated_rules"`
	OpenedAt        time.Time  `json:"opened_at"`
	LastSeen        time.Time  `json:"last_seen"`
	ResolvedAt      *time.Time `json:"resolved_at"`
}

type RCACandidate struct {
	Kind     string         `json:"kind"` // deploy|dependency
	Score    float64        `json:"score"`
	Service  string         `json:"service"`
	DeployID string         `json:"deploy_id,omitempty"`
	GitSHA   string         `json:"git_sha,omitempty"`
	Evidence map[string]any `json:"evidence,omitempty"`
}

type RCAResult struct {
	Service    string         `json:"service"`
	Since      time.Time      `json:"since"`
	Candidates []RCACandidate `json:"candidates"`
}

type OverlayMarker struct {
	Kind      string         `json:"kind"` // deploy|incident_open|incident_resolved
	Timestamp time.Time      `json:"timestamp"`
	Service   string         `json:"service"`
	Label     string         `json:"label"`
	Meta      map[string]any `json:"meta,omitempty"`
}

// ── params ─────────────────────────────────────────────────────────────────

type TopologyParams struct {
	SinceSeconds int    // ?since= (default 3600)
	Service      string // ?service= scopes blast radius to a focus service
}

type TimelineParams struct {
	TraceID     string
	Service     string
	Since       string // e.g. "1h" or an RFC 3339 timestamp
	IncludeInfo bool
}

type IncidentParams struct {
	Status  string // open|resolved|all (default open)
	Service string
	Limit   int
}

type RCAParams struct {
	Service    string
	IncidentID string
	Since      string
}

type OverlayParams struct {
	From    time.Time
	To      time.Time
	Service string
}

// ── methods ────────────────────────────────────────────────────────────────

// Topology returns the service dependency graph and blast radius.
func (s *InvestigationService) Topology(ctx context.Context, p TopologyParams) (*TopologyGraph, error) {
	q := url.Values{}
	if p.SinceSeconds > 0 {
		q.Set("since", strconv.Itoa(p.SinceSeconds))
	}
	if p.Service != "" {
		q.Set("service", p.Service)
	}
	var out TopologyGraph
	err := s.t.Get(ctx, "/v1/topology", transport.RequestOptions{Query: q}, &out)
	return &out, err
}

// Timeline returns the unified cross-signal investigation timeline.
func (s *InvestigationService) Timeline(ctx context.Context, p TimelineParams) ([]TimelineEvent, error) {
	q := url.Values{}
	if p.TraceID != "" {
		q.Set("trace_id", p.TraceID)
	}
	if p.Service != "" {
		q.Set("service", p.Service)
	}
	if p.Since != "" {
		q.Set("since", p.Since)
	}
	if p.IncludeInfo {
		q.Set("include_info", "true")
	}
	var out struct {
		Count  int             `json:"count"`
		Events []TimelineEvent `json:"events"`
	}
	err := s.t.Get(ctx, "/v1/timeline", transport.RequestOptions{Query: q}, &out)
	return out.Events, err
}

// Incidents returns the correlated incident feed.
func (s *InvestigationService) Incidents(ctx context.Context, p IncidentParams) ([]Incident, error) {
	q := url.Values{}
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	if p.Service != "" {
		q.Set("service", p.Service)
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	var out struct {
		Count     int        `json:"count"`
		Incidents []Incident `json:"incidents"`
	}
	err := s.t.Get(ctx, "/v1/incidents", transport.RequestOptions{Query: q}, &out)
	return out.Incidents, err
}

// RCA returns ranked root-cause candidates for a service or incident.
func (s *InvestigationService) RCA(ctx context.Context, p RCAParams) (*RCAResult, error) {
	q := url.Values{}
	if p.Service != "" {
		q.Set("service", p.Service)
	}
	if p.IncidentID != "" {
		q.Set("incident_id", p.IncidentID)
	}
	if p.Since != "" {
		q.Set("since", p.Since)
	}
	var out RCAResult
	err := s.t.Get(ctx, "/v1/rca", transport.RequestOptions{Query: q}, &out)
	return &out, err
}

// Overlays returns dashboard correlation markers (deploys, incident transitions).
func (s *InvestigationService) Overlays(ctx context.Context, p OverlayParams) ([]OverlayMarker, error) {
	q := url.Values{}
	if !p.From.IsZero() {
		q.Set("from", p.From.UTC().Format(time.RFC3339))
	}
	if !p.To.IsZero() {
		q.Set("to", p.To.UTC().Format(time.RFC3339))
	}
	if p.Service != "" {
		q.Set("service", p.Service)
	}
	var out struct {
		Markers []OverlayMarker `json:"markers"`
	}
	err := s.t.Get(ctx, "/v1/overlays", transport.RequestOptions{Query: q}, &out)
	return out.Markers, err
}
