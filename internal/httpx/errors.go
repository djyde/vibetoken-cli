package httpx

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// APIError is an error response from the API.
type APIError struct {
	Status    int    `json:"status"`
	Type      string `json:"type,omitempty"`
	Code      string `json:"code,omitempty"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "HTTP %d", e.Status)
	if e.Code != "" {
		fmt.Fprintf(&b, " %s", e.Code)
	} else if e.Type != "" {
		fmt.Fprintf(&b, " %s", e.Type)
	}
	fmt.Fprintf(&b, ": %s", e.Message)
	if e.RequestID != "" {
		fmt.Fprintf(&b, " (request_id %s)", e.RequestID)
	}
	return b.String()
}

// NetworkError reports a request that got no HTTP response. The server may
// still have accepted it.
type NetworkError struct {
	Err error
	// Retried is true when the request was safe to repeat and was retried.
	Retried bool
}

func (e *NetworkError) Error() string { return e.Err.Error() }

func (e *NetworkError) Unwrap() error { return e.Err }

// parseError decodes the common error shapes:
//
//	{"error": {"type": "...", "message": "...", "code": 400}}
//	{"error": "..."}
//	{"code": 401, "message": "...", "request_id": "..."}
func parseError(status int, h http.Header, body []byte) *APIError {
	e := &APIError{Status: status, RequestID: h.Get("X-Request-Id")}
	var raw struct {
		Error     json.RawMessage `json:"error"`
		Code      json.RawMessage `json:"code"`
		ErrorCode string          `json:"error_code"`
		Message   string          `json:"message"`
		Msg       string          `json:"msg"`
		Detail    json.RawMessage `json:"detail"`
		RequestID string          `json:"request_id"`
	}
	if json.Unmarshal(body, &raw) == nil {
		if raw.RequestID != "" {
			e.RequestID = raw.RequestID
		}
		e.Message = first(raw.Message, raw.Msg)
		e.Code = first(raw.ErrorCode, codeString(raw.Code))
		if len(raw.Error) > 0 {
			var inner struct {
				Type      string          `json:"type"`
				Message   string          `json:"message"`
				Code      json.RawMessage `json:"code"`
				RequestID string          `json:"request_id"`
			}
			if json.Unmarshal(raw.Error, &inner) == nil {
				e.Type = inner.Type
				e.Message = first(inner.Message, e.Message)
				e.Code = first(codeString(inner.Code), e.Code)
				e.RequestID = first(inner.RequestID, e.RequestID)
			} else {
				var s string
				if json.Unmarshal(raw.Error, &s) == nil {
					e.Message = first(s, e.Message)
				}
			}
		}
		if e.Message == "" && len(raw.Detail) > 0 {
			e.Message = string(raw.Detail)
		}
	}
	// A numeric code that only repeats the HTTP status adds nothing.
	if e.Code == strconv.Itoa(status) {
		e.Code = ""
	}
	if e.Message == "" {
		text := strings.TrimSpace(string(body))
		if len(text) > 300 {
			text = text[:300] + "…"
		}
		e.Message = first(text, http.StatusText(status), "unknown error")
	}
	return e
}

func codeString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return n.String()
	}
	return ""
}

func first(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
