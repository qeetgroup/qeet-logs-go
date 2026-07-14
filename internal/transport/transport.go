// Package transport is the shared HTTP execution engine for every resource in
// the root package: auth-header injection, JSON (de)serialisation, typed errors,
// timeouts, and retry/backoff on 429/5xx. It is the single owner of the concrete
// Error type — the root package re-exports it as a type alias (see errors.go) so
// resource files can return errors without importing the root package (which
// would create an import cycle).
//
// A Client builds two Transports: one bound to the query/admin API host and one
// bound to the ingest gateway host.
package transport

import (
	"net/http"
	"strings"
	"time"

	"github.com/qeetgroup/qeet-logs-go/internal/constants"
)

// Options configures a Transport.
type Options struct {
	APIKey      string // sent as X-Qeet-Api-Key unless BearerToken is set
	BearerToken string // if set, sent as Authorization: Bearer <token> instead of the API key

	BaseURL    string        // required (the host this transport talks to)
	HTTPClient *http.Client  // if nil, built from Timeout
	Timeout    time.Duration // used only when HTTPClient is nil; default constants.DefaultTimeout
	MaxRetries int           // default constants.DefaultMaxRetries
	// Headers are sent on every request — an escape hatch for tracing headers or
	// forward-compatible options. They cannot override the reserved
	// X-Qeet-Api-Key/Authorization/Accept/Content-Type/User-Agent headers.
	Headers http.Header
	// UserAgent, if set, is prepended to the SDK's own User-Agent string.
	UserAgent string
	// Logger is an optional per-request observability hook. Nil is a no-op.
	Logger Logger
}

// Transport is the shared HTTP client every resource's *Service embeds. Safe for
// concurrent use.
type Transport struct {
	apiKey      string
	bearerToken string
	baseURL     string
	hc          *http.Client
	maxRetries  int
	userAgent   string
	headers     http.Header
	logger      Logger
}

// New builds a Transport. Config errors are never panics — an empty APIKey
// surfaces as an authentication failure on the first request.
func New(opts Options) *Transport {
	base := opts.BaseURL
	if base == "" {
		base = constants.DefaultBaseURL
	}
	base = strings.TrimRight(base, "/")

	hc := opts.HTTPClient
	if hc == nil {
		timeout := opts.Timeout
		if timeout <= 0 {
			timeout = constants.DefaultTimeout
		}
		hc = &http.Client{Timeout: timeout}
	}
	maxRetries := opts.MaxRetries
	if maxRetries <= 0 {
		maxRetries = constants.DefaultMaxRetries
	}
	ua := UserAgent()
	if opts.UserAgent != "" {
		ua = opts.UserAgent + " " + ua
	}
	return &Transport{
		apiKey:      opts.APIKey,
		bearerToken: opts.BearerToken,
		baseURL:     base,
		hc:          hc,
		maxRetries:  maxRetries,
		userAgent:   ua,
		headers:     opts.Headers,
		logger:      opts.Logger,
	}
}

// BaseURL returns the configured (trimmed) base URL — used by the tail service to
// derive the WebSocket endpoint.
func (t *Transport) BaseURL() string { return t.baseURL }

// HTTPClient returns the underlying *http.Client.
func (t *Transport) HTTPClient() *http.Client { return t.hc }

// APIKey returns the configured API key — used by the tail service to set the
// upgrade request's auth header.
func (t *Transport) APIKey() string { return t.apiKey }

// BearerToken returns the configured bearer token, if any.
func (t *Transport) BearerToken() string { return t.bearerToken }
