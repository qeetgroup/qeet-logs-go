# Architecture

The Qeet Logs Go SDK is a thin, typed layer over the Qeet Logs HTTP API. It has
**zero third-party dependencies** — standard library only, including the WebSocket
client used for live tail.

## Shape

```
Client
├── api transport     → api.logs.qeet.in     (query, investigation, admin, shared)
└── ingest transport  → ingest.logs.qeet.in  (Ingest service only)
```

`New` builds two `internal/transport.Transport` instances from one `Config` — one
per host — and hands each service the transport for its host. Every resource is a
`*XService` field directly on `Client`; the comment banners (Ingest / Query /
Investigation / Administration / Shared) group them for documentation only.

Each service is a thin struct holding a `*transport.Transport`; methods map 1:1 to
endpoints. The transport (`internal/transport`) owns auth-header injection, JSON
(de)serialisation, typed errors, timeouts, and retry/backoff.

## Design decisions

### Two base URLs (not one)
Qeet Logs splits ingest onto a separate gateway host (`ingest.logs.qeet.in`) from
the query/admin API (`api.logs.qeet.in`). The SDK models this with two transports;
`Config.IngestBaseURL` overrides the gateway independently of `Config.BaseURL`.
This is the correctness fix over a single-base client, whose ingest calls would hit
the wrong host.

### Auth: API key by default, JWT optional
`X-Qeet-Api-Key` is the primary credential and the only one the ingest gateway
accepts. `Config.BearerToken` switches every request to `Authorization: Bearer`
(a Qeet ID OIDC token) for query/admin use.

### Errors are values, not panics
Every call returns `(*T, error)`; failures are always `*qeetlogs.Error` (a type
alias for the transport's concrete error, so resources return it without an import
cycle). Qeet Logs emits `{"error":"<message>"}`; the parser also tolerates the
nested `{"error":{"code","message"}}` form and non-JSON bodies.

### Retries
429 is always retried (the gateway rate-limits per tenant); a 5xx is retried only
for idempotent requests (GET/DELETE). `Retry-After` is honoured, else exponential
backoff with jitter. Budget: `Config.MaxRetries` (default 2).

### Rows are generic
A LogQL++ query can SELECT arbitrary columns or aggregates, so `QueryResult.Rows`
is `[]map[string]any`. `QueryResult.Decode` re-marshals rows into a typed slice
(e.g. `[]LogEntry`) when the shape is known.

### No cursor pagination
Unlike some Qeet SDKs, the Qeet Logs query API is LIMIT-based (default 100, max
1000) and admin lists return plain arrays, so there is no `All()`/iterator. Bound
result size with `QueryParams.Limit` and a time range.

### Zero-dependency WebSocket tail
Live tail is a WebSocket (`GET /v1/query/tail?q=<TAIL …>`). `internal/wsclient` is a
minimal RFC 6455 client (handshake, masked client frames, ping/pong, close) built
on `net`/`crypto/tls`/`crypto/rand`/`crypto/sha1` so the SDK stays dependency-free.
`Tail` closes the connection when the caller's context is cancelled.
