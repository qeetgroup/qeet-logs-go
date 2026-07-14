// Package constants holds default configuration values and wire-protocol
// constants shared across internal/transport and the root package. Kept
// dependency-free (stdlib only) so it can sit at the bottom of the internal
// import graph without risk of a cycle.
package constants

import "time"

const (
	// DefaultBaseURL is the query/admin API host, used when Config.BaseURL is empty.
	DefaultBaseURL = "https://api.logs.qeet.in"
	// DefaultIngestBaseURL is the ingest gateway host, used when Config.IngestBaseURL
	// is empty. Ingest lives on a separate host from query/admin.
	DefaultIngestBaseURL = "https://ingest.logs.qeet.in"
	// DefaultTimeout is the per-request timeout when no HTTPClient is supplied.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxRetries is the retry budget for 429/5xx on idempotent requests.
	DefaultMaxRetries = 2
	// MaxResponseBytes caps how much of a response body is read into memory. Set
	// generously: a LogQL++ query may return up to 1000 rows.
	MaxResponseBytes = 32 << 20 // 32 MiB
)

// HTTP header names used on every request/response.
const (
	HeaderAPIKey        = "X-Qeet-Api-Key"
	HeaderAuthorization = "Authorization"
	HeaderAccept        = "Accept"
	HeaderContentType   = "Content-Type"
	HeaderUserAgent     = "User-Agent"
	HeaderRequestID     = "X-Request-Id"
	HeaderRetryAfter    = "Retry-After"
)
