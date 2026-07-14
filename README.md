# qeet-logs-go

The official server-side **Go SDK for Qeet Logs** — ship logs, metrics, and traces;
run LogQL++ queries and live-tail results; and manage tenant resources (API keys,
alert rules, retention, dashboards, erasure, and more).

- **Zero third-party dependencies** — standard library only, including the live-tail
  WebSocket client.
- Talks to both Qeet Logs hosts: the **ingest gateway** (write) and the
  **query/admin API** (read/manage).
- Typed requests/responses, typed errors, automatic retries.

```bash
go get github.com/qeetgroup/qeet-logs-go
```

Requires Go 1.23+.

## Concepts

| Term | Meaning |
|---|---|
| **Ingest gateway** | `ingest.logs.qeet.in` — accepts writes (logs/metrics/traces). API-key auth, `logs:ingest` scope. |
| **Query/admin API** | `api.logs.qeet.in` — LogQL++ queries, live tail, investigation, and admin. |
| **API key** | Tenant credential sent as `X-Qeet-Api-Key` (`ql_…`). Scope it narrowly. |
| **LogQL++** | Qeet Logs' query language (`SEARCH`, `SELECT … FROM logs/metrics/traces/…`, `TAIL`). |

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	qeetlogs "github.com/qeetgroup/qeet-logs-go"
)

func main() {
	client := qeetlogs.New(qeetlogs.Config{
		APIKey: os.Getenv("QEET_LOGS_API_KEY"),
	})
	ctx := context.Background()

	// Ship a log to the ingest gateway.
	if _, err := client.Ingest.Log(ctx, qeetlogs.LogRecord{
		Service: "payments",
		Level:   "error",
		Message: "stripe webhook signature mismatch",
		Attributes: map[string]any{"request_id": "req_xyz"},
	}); err != nil {
		log.Fatal(err)
	}

	// Query stored logs.
	res, err := client.Query.Query(ctx, qeetlogs.QueryParams{
		Q:     `SELECT service, count() FROM logs WHERE level="error" GROUP BY service`,
		Limit: 100,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res.Columns, res.Count)
}
```

## Configuration

| Field | Default | Notes |
|---|---|---|
| `APIKey` | — | Tenant key, sent as `X-Qeet-Api-Key`. Required for ingest. |
| `BearerToken` | — | Use a Qeet ID OIDC JWT instead of the API key (query/admin only). |
| `BaseURL` | `https://api.logs.qeet.in` | Query/admin API host. |
| `IngestBaseURL` | `https://ingest.logs.qeet.in` | Ingest gateway host. |
| `HTTPClient` | 30s-timeout client | Bring your own for proxying/TLS. |
| `Timeout` | 30s | Per-request (ignored if `HTTPClient` set; does not bound live tail). |
| `MaxRetries` | 2 | Retry budget for 429/5xx on idempotent requests. |
| `Headers` | — | Extra headers on every request (reserved headers can't be overridden). |
| `UserAgent` | — | Prepended to the SDK's own User-Agent. |
| `Logger` | nil | Per-request observability hook. |

Local dev:

```go
client := qeetlogs.New(qeetlogs.Config{
	APIKey:        os.Getenv("QEET_LOGS_API_KEY"),
	BaseURL:       "http://localhost:8100",
	IngestBaseURL: "http://localhost:8101",
})
```

## Ingesting

```go
// Single record, or the fluent builder:
client.Ingest.Log(ctx, qeetlogs.LogRecord{Service: "api", Message: "ok"})
client.Ingest.New("api").Level("warn").Message("slow query").Attr("duration_ms", 850).NewTrace().Send(ctx)

// Batch (sent as NDJSON):
client.Ingest.Batch(ctx, []qeetlogs.LogRecord{ {Service: "api", Message: "a"}, {Service: "api", Message: "b"} })

// Other formats: GELF, Syslog, Metric, Trace, OTLPLogs/OTLPMetrics/OTLPTraces, PromWrite.
```

Recognised `LogRecord` fields become typed columns; `Attributes` are flattened onto
the record (extra keys are stored in the `body` column). Every ingest call returns
an `IngestResult{Accepted, Dropped, Errors}`.

### Zero-config buffered ingest

`client.Ingest.*` sends synchronously. For application logging, use a
`BufferedIngester` instead: `Log`/`Enqueue` never block, events are batched to
`/v1/ingest/batch` on a size or interval trigger, and every event is enriched from
the environment (`DetectDefaults`: `service`, `environment`, `git_sha`, `deploy_id`,
`k8s_*`, …). Call `Close` on shutdown to flush.

```go
buf := client.Buffered(qeetlogs.BufferOptions{}) // defaults: batch 100, flush 2s
defer buf.Close()
defer buf.Recover("payments") // capture panics as fatal events

buf.Log("payments", "error", "charge failed", map[string]any{"route": "/charge"})
```

## Querying

```go
res, _ := client.Query.Query(ctx, qeetlogs.QueryParams{Q: `SELECT * FROM logs WHERE level="error" LIMIT 100`})
var entries []qeetlogs.LogEntry
_ = res.Decode(&entries) // when rows map onto the logs schema

csv, _ := client.Query.CSV(ctx, qeetlogs.QueryParams{Q: `SELECT * FROM logs`})   // raw bytes
nl, _  := client.Query.NL(ctx, "payment errors in the last hour")               // {LogQLPP, Explanation}
```

`QueryResult` is `{Columns, Count, Rows []map[string]any}` — rows are generic
because a query may select arbitrary columns/aggregates. PromQL lives under
`client.PromQL` (`InstantQuery`, `RangeQuery`).

## Live tail (WebSocket)

```go
err := client.Tail.Tail(ctx, `TAIL FROM logs WHERE level="error"`, func(rec map[string]any) error {
	fmt.Println(rec["message"])
	return nil // return an error to stop early
})
```

`Tail` streams until the server closes the stream or `ctx` is cancelled (a cancelled
context returns `nil`).

## Investigation

`client.Investigation` exposes `Topology`, `Timeline`, `Incidents`, `RCA`, and
`Overlays`; `client.Changes` records and lists deploy/flag/config/rollback events.

## Administration

`client.APIKeys`, `client.AlertRules`, `client.Retention`, `client.Transform`,
`client.Dashboards` (incl. `Share`), `client.SavedSearches`, `client.DLQ`,
`client.Quota`, `client.Erasure`, and `client.Audit` — each maps to `/v1/admin/*`.
Public shared dashboards are read via `client.Shared.GetDashboard(ctx, token)`.

## Errors

```go
_, err := client.Query.Query(ctx, qeetlogs.QueryParams{Q: "…"})
var e *qeetlogs.Error
if errors.As(err, &e) {
	switch {
	case e.IsUnauthorized(): // 401
	case e.IsForbidden():    // 403 — missing scope
	case e.IsNotFound():     // 404
	case e.IsRateLimited():  // 429 — see e.RetryAfterSeconds
	}
}
```

`429` is always retried (per-tenant rate limiting); `5xx` is retried only for
idempotent requests. `Retry-After` is honoured, else exponential backoff.

## Versioning

Semantic Versioning. Pre-1.0, minor releases may include breaking changes — pin a
version and read [CHANGELOG.md](CHANGELOG.md).

## License

MIT — see [LICENSE](LICENSE).
