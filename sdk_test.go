package qeetlogs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// capture records the last request a test server received.
type capture struct {
	method      string
	path        string
	rawQuery    string
	header      http.Header
	body        []byte
	contentType string
}

// testServers spins up separate api + ingest servers that record requests and
// reply with the given status/body, and returns a client wired to both.
func testServers(t *testing.T, status int, respBody string) (*Client, *capture, *capture) {
	t.Helper()
	apiCap, ingestCap := &capture{}, &capture{}
	handler := func(cap *capture) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			cap.method, cap.path, cap.rawQuery = r.Method, r.URL.Path, r.URL.RawQuery
			cap.header = r.Header.Clone()
			cap.contentType = r.Header.Get("Content-Type")
			cap.body, _ = io.ReadAll(r.Body)
			w.Header().Set("X-Request-Id", "req_test")
			w.WriteHeader(status)
			_, _ = io.WriteString(w, respBody)
		}
	}
	apiSrv := httptest.NewServer(handler(apiCap))
	ingestSrv := httptest.NewServer(handler(ingestCap))
	t.Cleanup(apiSrv.Close)
	t.Cleanup(ingestSrv.Close)

	c := New(Config{
		APIKey:        "ql_test",
		BaseURL:       apiSrv.URL,
		IngestBaseURL: ingestSrv.URL,
	})
	return c, apiCap, ingestCap
}

func TestIngestLogHitsIngestHostWithFlatMessage(t *testing.T) {
	c, apiCap, ingestCap := testServers(t, http.StatusAccepted, `{"accepted":1,"dropped":0,"errors":0}`)

	res, err := c.Ingest.Log(context.Background(), LogRecord{
		Service:    "payments",
		Level:      "error",
		Message:    "charge failed",
		Attributes: map[string]any{"amount": 42},
	})
	if err != nil {
		t.Fatalf("Log: %v", err)
	}
	if res.Accepted != 1 {
		t.Fatalf("Accepted = %d, want 1", res.Accepted)
	}
	if apiCap.method != "" {
		t.Fatalf("ingest must not hit the api host (got %s %s)", apiCap.method, apiCap.path)
	}
	if ingestCap.method != http.MethodPost || ingestCap.path != "/v1/ingest" {
		t.Fatalf("got %s %s, want POST /v1/ingest", ingestCap.method, ingestCap.path)
	}
	if got := ingestCap.header.Get("X-Qeet-Api-Key"); got != "ql_test" {
		t.Fatalf("X-Qeet-Api-Key = %q, want ql_test", got)
	}
	var m map[string]any
	if err := json.Unmarshal(ingestCap.body, &m); err != nil {
		t.Fatalf("body not JSON object: %v (%s)", err, ingestCap.body)
	}
	if m["message"] != "charge failed" {
		t.Fatalf("body.message = %v, want 'charge failed'", m["message"])
	}
	if m["service"] != "payments" {
		t.Fatalf("body.service = %v", m["service"])
	}
	if _, nested := m["attributes"]; nested {
		t.Fatalf("attributes must be flattened, not nested: %s", ingestCap.body)
	}
	if m["amount"] != float64(42) {
		t.Fatalf("flattened attribute amount = %v, want 42", m["amount"])
	}
}

func TestIngestBatchIsNDJSON(t *testing.T) {
	c, _, ingestCap := testServers(t, http.StatusAccepted, `{"accepted":2}`)
	_, err := c.Ingest.Batch(context.Background(), []LogRecord{
		{Service: "a", Message: "one"},
		{Service: "b", Message: "two"},
	})
	if err != nil {
		t.Fatalf("Batch: %v", err)
	}
	if ingestCap.path != "/v1/ingest/batch" {
		t.Fatalf("path = %s, want /v1/ingest/batch", ingestCap.path)
	}
	if ingestCap.contentType != "application/x-ndjson" {
		t.Fatalf("content-type = %q, want application/x-ndjson", ingestCap.contentType)
	}
	lines := 0
	for _, b := range ingestCap.body {
		if b == '\n' {
			lines++
		}
	}
	if lines != 2 {
		t.Fatalf("NDJSON line count = %d, want 2 (%s)", lines, ingestCap.body)
	}
}

func TestQueryHitsAPIHostAndDecodes(t *testing.T) {
	c, apiCap, _ := testServers(t, http.StatusOK,
		`{"columns":["service","level"],"count":1,"rows":[{"service":"api","level":"error"}]}`)

	res, err := c.Query.Query(context.Background(), QueryParams{Q: `SELECT service, level FROM logs`, Limit: 10})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if apiCap.method != http.MethodGet || apiCap.path != "/v1/query" {
		t.Fatalf("got %s %s, want GET /v1/query", apiCap.method, apiCap.path)
	}
	if len(res.Columns) != 2 || res.Count != 1 || len(res.Rows) != 1 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.Rows[0]["service"] != "api" {
		t.Fatalf("row.service = %v", res.Rows[0]["service"])
	}
}

func TestQueryCSVReturnsRawBytes(t *testing.T) {
	c, apiCap, _ := testServers(t, http.StatusOK, "service,level\napi,error\n")
	out, err := c.Query.CSV(context.Background(), QueryParams{Q: `SELECT * FROM logs`})
	if err != nil {
		t.Fatalf("CSV: %v", err)
	}
	if string(out) != "service,level\napi,error\n" {
		t.Fatalf("CSV body = %q", out)
	}
	if apiCap.rawQuery == "" || !contains(apiCap.rawQuery, "format=csv") {
		t.Fatalf("query = %q, want format=csv", apiCap.rawQuery)
	}
}

func TestBearerTokenAuth(t *testing.T) {
	c := clientTo(t, http.StatusOK, `{}`, Config{BearerToken: "jwt.abc"})
	cap := lastReq(t, func() { _, _ = c.Query.Query(context.Background(), QueryParams{Q: "x"}) })
	if got := cap.header.Get("Authorization"); got != "Bearer jwt.abc" {
		t.Fatalf("Authorization = %q, want 'Bearer jwt.abc'", got)
	}
	if cap.header.Get("X-Qeet-Api-Key") != "" {
		t.Fatalf("X-Qeet-Api-Key should be empty when BearerToken is set")
	}
}

func TestErrorEnvelopeStringForm(t *testing.T) {
	c := clientTo(t, http.StatusNotFound, `{"error":"dashboard not found"}`, Config{APIKey: "k"})
	_, err := c.Dashboards.Get(context.Background(), "abc")
	var e *Error
	if !asError(err, &e) {
		t.Fatalf("err is not *Error: %v", err)
	}
	if !e.IsNotFound() || e.Message != "dashboard not found" {
		t.Fatalf("got %+v, want 404 'dashboard not found'", e)
	}
}

func TestErrorEnvelopeObjectForm(t *testing.T) {
	c := clientTo(t, http.StatusUnauthorized, `{"error":{"code":"unauthorized","message":"bad key"}}`, Config{APIKey: "k"})
	_, err := c.Query.Query(context.Background(), QueryParams{Q: "x"})
	var e *Error
	if !asError(err, &e) {
		t.Fatalf("err is not *Error: %v", err)
	}
	if !e.IsUnauthorized() || e.Message != "bad key" || e.Code != "unauthorized" {
		t.Fatalf("got %+v", e)
	}
	if e.RequestID != "req_test" {
		t.Fatalf("RequestID = %q, want req_test", e.RequestID)
	}
}

func TestAdminShareDashboard(t *testing.T) {
	c, apiCap, _ := testServers(t, http.StatusOK, `{"token":"tok123","path":"/shared/dashboards/tok123"}`)
	res, err := c.Dashboards.Share(context.Background(), "dash-1")
	if err != nil {
		t.Fatalf("Share: %v", err)
	}
	if apiCap.method != http.MethodPost || apiCap.path != "/v1/admin/dashboards/dash-1/share" {
		t.Fatalf("got %s %s", apiCap.method, apiCap.path)
	}
	if res.Token != "tok123" {
		t.Fatalf("token = %q", res.Token)
	}
}

func TestAPIKeysListWrapper(t *testing.T) {
	c, apiCap, _ := testServers(t, http.StatusOK, `{"keys":[{"id":"1","name":"ci"},{"id":"2","name":"cd"}]}`)
	keys, err := c.APIKeys.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if apiCap.path != "/v1/admin/api-keys" {
		t.Fatalf("path = %s", apiCap.path)
	}
	if len(keys) != 2 || keys[0].Name != "ci" {
		t.Fatalf("keys = %+v", keys)
	}
}

// ── small test helpers ───────────────────────────────────────────────────────

func clientTo(t *testing.T, status int, body string, cfg Config) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastCapture.method, lastCapture.path = r.Method, r.URL.Path
		lastCapture.header = r.Header.Clone()
		w.Header().Set("X-Request-Id", "req_test")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	cfg.BaseURL = srv.URL
	cfg.IngestBaseURL = srv.URL
	return New(cfg)
}

var lastCapture = &capture{}

func lastReq(t *testing.T, fn func()) *capture {
	t.Helper()
	lastCapture = &capture{}
	fn()
	return lastCapture
}

func asError(err error, target **Error) bool {
	if err == nil {
		return false
	}
	e, ok := err.(*Error)
	if ok {
		*target = e
	}
	return ok
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
