package qeetlogs

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/qeetgroup/qeet-logs-go/internal/transport"
)

// IngestService is the write path — it targets the ingest gateway host and
// requires the logs:ingest scope. All methods return an IngestResult (HTTP 202).
type IngestService struct{ t *transport.Transport }

// Log ships a single structured log record (POST /v1/ingest).
func (s *IngestService) Log(ctx context.Context, r LogRecord) (*IngestResult, error) {
	var out IngestResult
	err := s.t.Post(ctx, "/v1/ingest", r, &out)
	return &out, err
}

// Batch ships many records as newline-delimited JSON (POST /v1/ingest/batch).
// Per-line parse errors are counted in the result's Errors, not returned as an
// error. An empty slice is a no-op.
func (s *IngestService) Batch(ctx context.Context, records []LogRecord) (*IngestResult, error) {
	if len(records) == 0 {
		return &IngestResult{}, nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf) // writes one JSON object + newline per Encode
	for i := range records {
		if err := enc.Encode(records[i]); err != nil {
			return nil, fmt.Errorf("qeetlogs: encode record %d: %w", i, err)
		}
	}
	var out IngestResult
	err := s.t.Do(ctx, "POST", "/v1/ingest/batch", transport.RequestOptions{
		RawBody:        buf.Bytes(),
		RawContentType: "application/x-ndjson",
	}, &out)
	return &out, err
}

// GELF ships a Graylog Extended Log Format payload (POST /v1/ingest/gelf).
func (s *IngestService) GELF(ctx context.Context, payload any) (*IngestResult, error) {
	var out IngestResult
	err := s.t.Post(ctx, "/v1/ingest/gelf", payload, &out)
	return &out, err
}

// Syslog ships a raw RFC 5424 syslog line (POST /v1/ingest/syslog).
func (s *IngestService) Syslog(ctx context.Context, line string) (*IngestResult, error) {
	var out IngestResult
	err := s.t.Do(ctx, "POST", "/v1/ingest/syslog", transport.RequestOptions{
		RawBody:        []byte(line),
		RawContentType: "text/plain",
	}, &out)
	return &out, err
}

// Metric ships a single metric data point (POST /v1/metrics).
func (s *IngestService) Metric(ctx context.Context, m MetricRecord) (*IngestResult, error) {
	var out IngestResult
	err := s.t.Post(ctx, "/v1/metrics", m, &out)
	return &out, err
}

// Trace ships a single span (POST /v1/traces).
func (s *IngestService) Trace(ctx context.Context, sp SpanRecord) (*IngestResult, error) {
	var out IngestResult
	err := s.t.Post(ctx, "/v1/traces", sp, &out)
	return &out, err
}

// OTLPLogs forwards an OTLP/HTTP ExportLogsServiceRequest as JSON (POST /v1/logs).
// payload is marshaled as JSON; for protobuf, send it yourself with a custom body.
func (s *IngestService) OTLPLogs(ctx context.Context, payload any) (*IngestResult, error) {
	return s.otlp(ctx, "/v1/logs", payload)
}

// OTLPMetrics forwards an OTLP/HTTP ExportMetricsServiceRequest as JSON
// (POST /v1/metrics).
func (s *IngestService) OTLPMetrics(ctx context.Context, payload any) (*IngestResult, error) {
	return s.otlp(ctx, "/v1/metrics", payload)
}

// OTLPTraces forwards an OTLP/HTTP ExportTraceServiceRequest as JSON
// (POST /v1/traces).
func (s *IngestService) OTLPTraces(ctx context.Context, payload any) (*IngestResult, error) {
	return s.otlp(ctx, "/v1/traces", payload)
}

func (s *IngestService) otlp(ctx context.Context, path string, payload any) (*IngestResult, error) {
	var out IngestResult
	err := s.t.Post(ctx, path, payload, &out)
	return &out, err
}

// PromWrite forwards a Prometheus remote_write request (POST /api/v1/write). body
// must be the Snappy-compressed protobuf WriteRequest; this sets the matching
// Content-Type and Content-Encoding. Returns 204 (no body) on success. Most
// deployments point Prometheus's own `remote_write` at this URL instead.
func (s *IngestService) PromWrite(ctx context.Context, body []byte) error {
	return s.t.Do(ctx, "POST", "/api/v1/write", transport.RequestOptions{
		RawBody:        body,
		RawContentType: "application/x-protobuf",
		ExtraHeaders:   map[string]string{"Content-Encoding": "snappy"},
	}, nil)
}

// LogBuilder fluently assembles a LogRecord. Start one with New, chain setters,
// then Send.
type LogBuilder struct {
	svc    *IngestService
	record LogRecord
}

// New starts a LogBuilder for the given service.
func (s *IngestService) New(service string) *LogBuilder {
	return &LogBuilder{svc: s, record: LogRecord{Service: service}}
}

func (b *LogBuilder) Level(level string) *LogBuilder     { b.record.Level = level; return b }
func (b *LogBuilder) Message(msg string) *LogBuilder     { b.record.Message = msg; return b }
func (b *LogBuilder) Trace(traceID string) *LogBuilder   { b.record.TraceID = traceID; return b }
func (b *LogBuilder) Span(spanID string) *LogBuilder     { b.record.SpanID = spanID; return b }
func (b *LogBuilder) Environment(env string) *LogBuilder { b.record.Environment = env; return b }

// Attr adds one arbitrary flat field.
func (b *LogBuilder) Attr(key string, val any) *LogBuilder {
	if b.record.Attributes == nil {
		b.record.Attributes = make(map[string]any)
	}
	b.record.Attributes[key] = val
	return b
}

// NewTrace generates and attaches a fresh 128-bit trace ID (32 hex chars).
func (b *LogBuilder) NewTrace() *LogBuilder {
	var buf [16]byte
	_, _ = rand.Read(buf[:])
	b.record.TraceID = hex.EncodeToString(buf[:])
	return b
}

// Send emits the record. Message is required.
func (b *LogBuilder) Send(ctx context.Context) (*IngestResult, error) {
	if b.record.Message == "" {
		return nil, fmt.Errorf("qeetlogs: Message is required")
	}
	return b.svc.Log(ctx, b.record)
}
