package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/qeetgroup/qeet-logs-go/internal/constants"
)

// Error is returned by every failed API call. Inspect Status or use the Is*
// helpers; errors.As(err, &qeetlogs.Error{}) unwraps it (qeetlogs.Error is a type
// alias for this struct — see the root package's errors.go).
type Error struct {
	Status            int
	Code              string
	Message           string
	RequestID         string
	RetryAfterSeconds int // set on 429 when the server provided Retry-After
}

func (e *Error) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("qeetlogs: %s (status %d, code %q, request %s)", e.Message, e.Status, e.Code, e.RequestID)
	}
	return fmt.Sprintf("qeetlogs: %s (status %d, code %q)", e.Message, e.Status, e.Code)
}

func (e *Error) IsUnauthorized() bool { return e.Status == http.StatusUnauthorized }
func (e *Error) IsForbidden() bool    { return e.Status == http.StatusForbidden }
func (e *Error) IsNotFound() bool     { return e.Status == http.StatusNotFound }
func (e *Error) IsRateLimited() bool  { return e.Status == http.StatusTooManyRequests }

// parseErrorBody maps a non-2xx response body to an *Error. Qeet Logs handlers
// emit {"error":"<message>"} (a plain string); this also tolerates the nested
// {"error":{"code","message"}} form and non-JSON bodies (a proxy's HTML page).
func parseErrorBody(status int, body []byte, requestID string, retryAfterSec int) *Error {
	var env struct {
		Error json.RawMessage `json:"error"`
	}
	code, msg := "", ""
	if json.Unmarshal(body, &env) == nil && len(env.Error) > 0 {
		var s string
		if json.Unmarshal(env.Error, &s) == nil {
			msg = s
		} else {
			var obj struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}
			if json.Unmarshal(env.Error, &obj) == nil {
				code, msg = obj.Code, obj.Message
			}
		}
	}
	if code == "" {
		code = "http_" + strconv.Itoa(status)
	}
	if msg == "" {
		msg = "request failed with status " + strconv.Itoa(status)
	}
	return &Error{Status: status, Code: code, Message: msg, RequestID: requestID, RetryAfterSeconds: retryAfterSec}
}

// readResponse reads (capped) the body, and on success unmarshals into out (if
// non-nil and the body is non-empty); on failure it returns a mapped *Error. A
// *[]byte out receives the raw body verbatim (for CSV/NDJSON). 204 short-circuits
// to a nil error.
func readResponse(res *http.Response, out any) error {
	requestID := res.Header.Get(constants.HeaderRequestID)
	if res.StatusCode == http.StatusNoContent {
		return nil
	}
	data, _ := io.ReadAll(io.LimitReader(res.Body, constants.MaxResponseBytes))
	if res.StatusCode >= 300 {
		return parseErrorBody(res.StatusCode, data, requestID, int(retryAfterDuration(res).Seconds()))
	}
	if bp, ok := out.(*[]byte); ok {
		*bp = data
		return nil
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("qeetlogs: decode response: %w", err)
		}
	}
	return nil
}
