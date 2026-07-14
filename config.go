package qeetlogs

import (
	"net/http"
	"time"
)

// Config configures the client. APIKey is required for ingest and is the primary
// credential for query/admin; alternatively set BearerToken to authenticate
// query/admin calls with a Qeet ID OIDC JWT (the ingest gateway accepts API keys
// only).
type Config struct {
	// APIKey is a tenant API key, sent as the X-Qeet-Api-Key header.
	APIKey string

	// BearerToken, if set, is sent as `Authorization: Bearer <token>` instead of
	// the API key — a Qeet ID OIDC access token for query/admin access.
	BearerToken string

	// BaseURL overrides the default query/admin API host
	// (https://api.logs.qeet.in) — set it to point at a self-hosted instance or
	// http://localhost:8100 for local dev.
	BaseURL string

	// IngestBaseURL overrides the default ingest gateway host
	// (https://ingest.logs.qeet.in) — e.g. http://localhost:8101 for local dev.
	// The Ingest service targets this host; every other service targets BaseURL.
	IngestBaseURL string

	// HTTPClient overrides the transport entirely (custom proxying, TLS config,
	// etc.). If set, Timeout below is ignored. The same client is shared by both
	// the API and ingest transports.
	HTTPClient *http.Client

	// Timeout sets the per-request timeout when HTTPClient is nil (default 30s).
	// Note: this does NOT bound the live-tail WebSocket, which streams until the
	// context is cancelled.
	Timeout time.Duration

	// MaxRetries is the retry budget for 429/5xx on idempotent requests (default 2).
	MaxRetries int

	// Headers are sent on every request — an escape hatch for tracing headers or
	// forward-compatible options. They cannot override the reserved
	// X-Qeet-Api-Key/Authorization/Accept/Content-Type/User-Agent headers.
	Headers http.Header

	// UserAgent, if set, is prepended to the SDK's own User-Agent string
	// (e.g. "myapp/1.2.0") rather than replacing it.
	UserAgent string

	// Logger is an optional per-request observability hook. Nil is a no-op.
	Logger Logger
}
