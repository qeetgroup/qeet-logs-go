package qeetlogs

import (
	"encoding/json"
	"time"
)

// LogRecord is a single structured log entry to ingest. The wire format is a flat
// JSON object: recognised fields are promoted to typed columns and any Attributes
// are flattened alongside them (extra top-level keys are stored in the structured
// `body` column by the gateway). Service and Message are the meaningful fields.
type LogRecord struct {
	// Timestamp defaults to ingest time when zero.
	Timestamp time.Time
	// Service is the originating service name (required).
	Service string
	// Level is the severity: trace|debug|info|warn|error|fatal (defaults to info).
	Level string
	// Message is the canonical human-readable log message (required).
	Message string
	// TraceID / SpanID link this record to a distributed trace.
	TraceID string
	SpanID  string
	// Environment (e.g. "production"), and common enrichment fields.
	Environment  string
	GitSHA       string
	DeployID     string
	PRNumber     string
	K8sNamespace string
	K8sPod       string
	K8sNode      string
	// UserID is pseudonymised before storage and never stored raw.
	UserID string
	// Attributes are arbitrary extra fields flattened onto the record (they land in
	// the `body` column). Reserved keys above win over Attributes on conflict.
	Attributes map[string]any
}

// MarshalJSON emits the flat object the ingest gateway expects: Attributes first,
// then the typed fields (which override any same-named attribute).
func (r LogRecord) MarshalJSON() ([]byte, error) {
	m := make(map[string]any, len(r.Attributes)+8)
	for k, v := range r.Attributes {
		m[k] = v
	}
	if !r.Timestamp.IsZero() {
		m["timestamp"] = r.Timestamp.UTC().Format(time.RFC3339Nano)
	}
	m["service"] = r.Service
	m["message"] = r.Message
	setIf := func(k, v string) {
		if v != "" {
			m[k] = v
		}
	}
	setIf("level", r.Level)
	setIf("trace_id", r.TraceID)
	setIf("span_id", r.SpanID)
	setIf("environment", r.Environment)
	setIf("git_sha", r.GitSHA)
	setIf("deploy_id", r.DeployID)
	setIf("pr_number", r.PRNumber)
	setIf("k8s_namespace", r.K8sNamespace)
	setIf("k8s_pod", r.K8sPod)
	setIf("k8s_node", r.K8sNode)
	setIf("user_id", r.UserID)
	return json.Marshal(m)
}

// MetricRecord is a single metric data point for POST /v1/metrics.
type MetricRecord struct {
	MetricName  string            `json:"metric_name"`
	MetricType  string            `json:"metric_type,omitempty"` // gauge|sum|histogram|exponential_histogram|summary
	Service     string            `json:"service"`
	Environment string            `json:"environment,omitempty"`
	Value       float64           `json:"value"`
	Count       int64             `json:"count,omitempty"`
	Sum         float64           `json:"sum,omitempty"`
	Timestamp   *time.Time        `json:"timestamp,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

// SpanRecord is a single span for POST /v1/traces.
type SpanRecord struct {
	TraceID           string            `json:"trace_id"`
	SpanID            string            `json:"span_id"`
	ParentSpanID      string            `json:"parent_span_id,omitempty"`
	Service           string            `json:"service"`
	Environment       string            `json:"environment,omitempty"`
	Name              string            `json:"name"`
	StartTimeUnixNano int64             `json:"start_time_unix_nano"`
	EndTimeUnixNano   int64             `json:"end_time_unix_nano"`
	Attributes        map[string]string `json:"attributes,omitempty"`
}

// IngestResult is the gateway's accept/drop/error tally (HTTP 202).
type IngestResult struct {
	Accepted int64 `json:"accepted"`
	Dropped  int64 `json:"dropped"`
	Errors   int64 `json:"errors"`
}
