# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); this project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html) (pre-1.0: minor
versions may include breaking changes).

## [Unreleased]

### Added

- **Zero-config buffered ingest** (`client.Buffered(opts)` → `*BufferedIngester`):
  non-blocking `Log`/`Enqueue` (drop-on-saturation, never stalls the caller), a
  background goroutine that batches to `/v1/ingest/batch` on a size or interval
  trigger, and `Flush`/`Close` for graceful drain.
- **Environment auto-enrichment** (`DetectDefaults`): `service`, `environment`,
  `git_sha`, `deploy_id`, `pr_number`, and `k8s_*` are detected from well-known
  env vars and stamped on every buffered event unless set explicitly.
- **Panic auto-capture** (`BufferedIngester.Recover(service)`): `defer` it at a
  goroutine boundary to record a `fatal` event, flush, and re-panic.

## [0.1.0]

Initial release. Server-side Go SDK for Qeet Logs.

### Added

- `Client` talking to both hosts — the ingest gateway (write) and the query/admin
  API (read/manage) — via `Config.BaseURL` and `Config.IngestBaseURL`.
- Auth via `X-Qeet-Api-Key` (`Config.APIKey`) or a Qeet ID Bearer JWT
  (`Config.BearerToken`).
- **Ingest**: `Log` (single), `Batch` (NDJSON), `GELF`, `Syslog`, `Metric`,
  `Trace`, `OTLPLogs/OTLPMetrics/OTLPTraces`, `PromWrite`, plus a fluent
  `Ingest.New(service)…Send()` builder.
- **Query**: LogQL++ `Query` (columns/count/rows), `CSV`, `NDJSON`, natural-language
  `NL`, and `AuthEvents`.
- **Tail**: live-tail over WebSocket, zero third-party dependencies.
- **Investigation**: `Topology`, `Timeline`, `Incidents`, `RCA`, `Overlays`.
- **PromQL**: `InstantQuery`, `RangeQuery`.
- **Changes**: `Create`, `List`.
- **Administration**: API keys, alert rules, retention, transform, dashboards
  (incl. share), saved searches, DLQ, quota, erasure, audit.
- **Shared**: public shared-dashboard reads.
- Typed errors (`*Error` with `IsUnauthorized/IsForbidden/IsNotFound/IsRateLimited`)
  and automatic retry/backoff on 429/5xx (idempotent methods), honouring
  `Retry-After`.
