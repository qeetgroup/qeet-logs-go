package qeetlogs

import (
	"github.com/qeetgroup/qeet-logs-go/internal/constants"
	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// Client is the Qeet Logs API client. Construct once with New and reuse it; it is
// safe for concurrent use. Every resource sits directly on Client as a *XService
// field — the comment banners group them for documentation only.
type Client struct {
	// Ingest — write path (targets the ingest gateway host).
	Ingest *IngestService

	// Query & investigation — read path (targets the query/admin API host).
	Query         *QueryService
	Tail          *TailService
	PromQL        *PromQLService
	Changes       *ChangesService
	Investigation *InvestigationService

	// Administration — tenant operations (query/admin API host).
	APIKeys       *APIKeysService
	AlertRules    *AlertRulesService
	Retention     *RetentionService
	Transform     *TransformService
	Dashboards    *DashboardsService
	SavedSearches *SavedSearchesService
	DLQ           *DLQService
	Quota         *QuotaService
	Erasure       *ErasureService
	Audit         *AuditService

	// Shared — public, unauthenticated reads (query/admin API host).
	Shared *SharedService

	api    *transport.Transport
	ingest *transport.Transport
}

// New builds a client. APIKey (or BearerToken) authenticates every request.
func New(cfg Config) *Client {
	common := func(baseURL string) transport.Options {
		return transport.Options{
			APIKey:      cfg.APIKey,
			BearerToken: cfg.BearerToken,
			BaseURL:     baseURL,
			HTTPClient:  cfg.HTTPClient,
			Timeout:     cfg.Timeout,
			MaxRetries:  cfg.MaxRetries,
			Headers:     cfg.Headers,
			UserAgent:   cfg.UserAgent,
			Logger:      cfg.Logger,
		}
	}

	apiBase := cfg.BaseURL
	if apiBase == "" {
		apiBase = constants.DefaultBaseURL
	}
	ingestBase := cfg.IngestBaseURL
	if ingestBase == "" {
		ingestBase = constants.DefaultIngestBaseURL
	}

	apiT := transport.New(common(apiBase))
	ingestT := transport.New(common(ingestBase))

	return &Client{
		api:    apiT,
		ingest: ingestT,

		Ingest: &IngestService{t: ingestT},

		Query:         &QueryService{t: apiT},
		Tail:          &TailService{t: apiT},
		PromQL:        &PromQLService{t: apiT},
		Changes:       &ChangesService{t: apiT},
		Investigation: &InvestigationService{t: apiT},

		APIKeys:       &APIKeysService{t: apiT},
		AlertRules:    &AlertRulesService{t: apiT},
		Retention:     &RetentionService{t: apiT},
		Transform:     &TransformService{t: apiT},
		Dashboards:    &DashboardsService{t: apiT},
		SavedSearches: &SavedSearchesService{t: apiT},
		DLQ:           &DLQService{t: apiT},
		Quota:         &QuotaService{t: apiT},
		Erasure:       &ErasureService{t: apiT},
		Audit:         &AuditService{t: apiT},

		Shared: &SharedService{t: apiT},
	}
}
