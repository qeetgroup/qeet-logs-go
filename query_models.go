package qeetlogs

import (
	"encoding/json"
	"net/url"
	"strconv"
	"time"
)

// QueryParams controls a LogQL++ query.
type QueryParams struct {
	// Q is the LogQL++ statement, e.g.
	// `SELECT service, count() FROM logs WHERE level="error" GROUP BY service`.
	Q string
	// From / To bound the time range (optional convenience params).
	From time.Time
	To   time.Time
	// Limit caps rows returned (server default 100, max 1000).
	Limit int
	// Services filters by service (comma-separated).
	Services string
	// Level filters by severity.
	Level string
}

func (p QueryParams) values() url.Values {
	q := url.Values{}
	if p.Q != "" {
		q.Set("q", p.Q)
	}
	if !p.From.IsZero() {
		q.Set("from", p.From.UTC().Format(time.RFC3339))
	}
	if !p.To.IsZero() {
		q.Set("to", p.To.UTC().Format(time.RFC3339))
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Services != "" {
		q.Set("services", p.Services)
	}
	if p.Level != "" {
		q.Set("level", p.Level)
	}
	return q
}

// QueryResult is the JSON response from the query API: a column list, a row count,
// and the rows themselves as generic maps (a LogQL++ query may SELECT arbitrary
// columns or aggregates, so rows are not a fixed struct). Use Decode to unmarshal
// the rows into a typed slice such as []LogEntry.
type QueryResult struct {
	Columns []string         `json:"columns"`
	Count   int              `json:"count"`
	Rows    []map[string]any `json:"rows"`
}

// Decode re-marshals the rows and unmarshals them into v (e.g. *[]LogEntry).
func (r *QueryResult) Decode(v any) error {
	b, err := json.Marshal(r.Rows)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// LogEntry is the conventional shape of a row from the `logs` table. It is a
// convenience for Decode; queries selecting other columns/aggregates won't map
// onto it.
type LogEntry struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Timestamp    time.Time `json:"timestamp"`
	Service      string    `json:"service"`
	Environment  string    `json:"environment"`
	Level        string    `json:"level"`
	Message      string    `json:"message"`
	Body         string    `json:"body"`
	TraceID      string    `json:"trace_id"`
	SpanID       string    `json:"span_id"`
	GitSHA       string    `json:"git_sha"`
	DeployID     string    `json:"deploy_id"`
	K8sNamespace string    `json:"k8s_namespace"`
	K8sPod       string    `json:"k8s_pod"`
	K8sNode      string    `json:"k8s_node"`
}

// NLQueryResult is the AI-generated query returned by QueryService.NL.
type NLQueryResult struct {
	LogQLPP     string `json:"loqlpp"`
	Explanation string `json:"explanation"`
}
