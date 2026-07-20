package qeetlogs

import "time"

// APIKey is a tenant API key. Key is populated only in the Create response — store
// it, it cannot be retrieved again.
type APIKey struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Scopes    []string  `json:"scopes"`
	Prefix    string    `json:"prefix,omitempty"`
	Key       string    `json:"key,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// CreateAPIKeyInput is the body for APIKeys.Create.
type CreateAPIKeyInput struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}

// AlertChannel is a delivery target for an alert rule.
type AlertChannel struct {
	Type   string `json:"type"` // webhook|notify
	Target string `json:"target"`
}

// AlertRule is a threshold/absence alerting rule.
type AlertRule struct {
	ID             string         `json:"id,omitempty"`
	TenantID       string         `json:"tenant_id,omitempty"`
	Name           string         `json:"name"`
	Kind           string         `json:"kind"` // threshold|absence
	Query          string         `json:"query"`
	ThresholdCount int            `json:"threshold_count"`
	WindowMinutes  int            `json:"window_minutes"`
	Service        *string        `json:"service,omitempty"`
	Channels       []AlertChannel `json:"channels"`
	CreatedAt      *time.Time     `json:"created_at,omitempty"`
}

// RetentionConfig is the tenant's retention + PII-masking config.
type RetentionConfig struct {
	TenantID      string            `json:"tenant_id,omitempty"`
	RetentionDays int               `json:"retention_days"`
	PIIMaskFields map[string]string `json:"pii_mask_fields,omitempty"` // field -> mask|hash|drop_field|drop_record
	UpdatedAt     *time.Time        `json:"updated_at,omitempty"`
}

// TransformProgram is the VRL-inspired per-tenant remap program.
type TransformProgram struct {
	Program string `json:"program"`
	Version int    `json:"version,omitempty"`
	Enabled bool   `json:"enabled"`
}

// DashboardPanel is one panel on a dashboard.
type DashboardPanel struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"` // line|bar|table|stat
	Title string `json:"title"`
	Query string `json:"query"`
}

// Dashboard is a saved dashboard. ShareToken is present after Share.
type Dashboard struct {
	ID         string           `json:"id,omitempty"`
	TenantID   string           `json:"tenant_id,omitempty"`
	Name       string           `json:"name"`
	Panels     []DashboardPanel `json:"panels,omitempty"`
	ShareToken *string          `json:"share_token,omitempty"`
	CreatedAt  *time.Time       `json:"created_at,omitempty"`
	UpdatedAt  *time.Time       `json:"updated_at,omitempty"`
}

// ShareResult is the response to Dashboards.Share.
type ShareResult struct {
	Token string `json:"token"`
	Path  string `json:"path"`
}

// SuggestedDashboardPanel is one panel of a suggested dashboard.
type SuggestedDashboardPanel struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Type        string `json:"type"` // timeseries|stat|bar|table
	Query       string `json:"query"`
	Description string `json:"description,omitempty"`
}

// SuggestedDashboard is a ranked, ready-to-save dashboard derived from activity.
type SuggestedDashboard struct {
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Kind        string                    `json:"kind"`       // service-health|error-hotspots|traffic-overview|latency
	Confidence  float64                   `json:"confidence"` // 0..1
	Reason      string                    `json:"reason"`
	Panels      []SuggestedDashboardPanel `json:"panels"`
}

// SuggestedDashboards is the response to Dashboards.Suggested.
type SuggestedDashboards struct {
	WindowSeconds int                  `json:"window_seconds"`
	GeneratedAt   time.Time            `json:"generated_at"`
	Suggestions   []SuggestedDashboard `json:"suggestions"`
}

// SavedSearch is a stored LogQL++ search.
type SavedSearch struct {
	ID        string     `json:"id,omitempty"`
	TenantID  string     `json:"tenant_id,omitempty"`
	Name      string     `json:"name"`
	Query     string     `json:"query"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

// ErasureInput is the body for Erasure.Create. At least one of UserLinkageKey or
// TimeFrom/TimeTo is required.
type ErasureInput struct {
	UserLinkageKey string     `json:"user_linkage_key,omitempty"`
	TimeFrom       *time.Time `json:"time_from,omitempty"`
	TimeTo         *time.Time `json:"time_to,omitempty"`
}

// ErasureRequest is a DPDP/GDPR data-subject erasure request.
type ErasureRequest struct {
	ID             string         `json:"id"`
	TenantID       string         `json:"tenant_id"`
	UserLinkageKey string         `json:"user_linkage_key,omitempty"`
	TimeFrom       *time.Time     `json:"time_from,omitempty"`
	TimeTo         *time.Time     `json:"time_to,omitempty"`
	Status         string         `json:"status"` // pending|completed|failed
	Receipt        map[string]any `json:"receipt,omitempty"`
	RequestedAt    time.Time      `json:"requested_at"`
	CompletedAt    *time.Time     `json:"completed_at"`
}

// QuotaUsage is the tenant's calendar-month usage.
type QuotaUsage struct {
	TenantID      string    `json:"tenant_id"`
	PeriodStart   time.Time `json:"period_start"`
	PeriodEnd     time.Time `json:"period_end"`
	Events        int64     `json:"events"`
	BytesStored   int64     `json:"bytes_stored"`
	RetentionDays int       `json:"retention_days"`
}

// DLQEvent is a dead-lettered ingest event.
type DLQEvent struct {
	ID         string         `json:"id"`
	TenantID   string         `json:"tenant_id"`
	Payload    map[string]any `json:"payload,omitempty"`
	ErrorMsg   string         `json:"error_msg,omitempty"`
	Attempt    int            `json:"attempt"`
	Status     string         `json:"status"` // pending|replayed|dropped
	CreatedAt  time.Time      `json:"created_at"`
	ReplayedAt *time.Time     `json:"replayed_at"`
}

// AuditEntry is one row of the tamper-evident audit log.
type AuditEntry struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	Actor      string    `json:"actor"`
	Action     string    `json:"action"`
	Resource   string    `json:"resource"`
	ResourceID string    `json:"resource_id"`
	Status     string    `json:"status"` // ok|denied|error
	IP         string    `json:"ip"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
}
