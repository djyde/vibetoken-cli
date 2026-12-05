// Package httpx is the HTTP client every provider call goes through. It
// handles credentials, retries with backoff, dry runs, logging, and error
// decoding. It knows nothing about any particular provider.
package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ErrDryRun is returned instead of sending a request when DryRun is set.
var ErrDryRun = errors.New("dry run: request not sent")

// Client calls one provider.
type Client struct {
	BaseURL string
	// Authorize adds the provider's credentials to a request. A nil
	// Authorize sends requests without credentials.
	Authorize  func(*http.Request) error
	UserAgent  string
	HTTP       *http.Client
	MaxRetries int

	// DryRun writes each request to DryRunOut as JSON and returns ErrDryRun.
	DryRun    bool
	DryRunOut io.Writer
	// Log, when set, receives one line per request attempt and response.
	Log io.Writer
}

// Request describes one call.
type Request struct {
	Method      string
	Path        string // relative to BaseURL, or an absolute URL
	Body        []byte
	ContentType string
	Header      map[string]string
	// Idempotent marks a request that is safe to repeat after a network
	// error or server error. GET requests always are.
	Idempotent bool
}

// Response is a fully read response.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// Do sends req and reads the whole response. Statuses of 400 and above
// return an *APIError.
func (c *Client) Do(ctx context.Context, req Request) (*Response, error) {
	resp, err := c.send(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return &Response{Status: resp.StatusCode, Header: resp.Header, Body: body}, nil
}

// Open sends a GET request for rawURL and returns the open response for
// streaming, such as a file download. withAuth adds the provider's
// credentials; result links on a CDN must not receive them.
func (c *Client) Open(ctx context.Context, rawURL string, withAuth bool) (*http.Response, error) {
	cc := *c
	cc.DryRun = false
	if !withAuth {
		cc.Authorize = nil
	}
	return cc.send(ctx, Request{Method: http.MethodGet, Path: rawURL})
}

// URL resolves path against BaseURL.
func (c *Client) URL(path string) (string, error) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path, nil
	}
	base, err := url.Parse(strings.TrimRight(c.BaseURL, "/"))
	if err != nil {
		return "", fmt.Errorf("invalid base URL %q: %w", c.BaseURL, err)
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	rel, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("invalid path %q: %w", path, err)
	}
	// Keep any path prefix on the base URL, such as https://host/api.
	u := *base
	u.Path = strings.TrimRight(base.Path, "/") + rel.Path
	if rel.RawPath != "" {
		u.RawPath = strings.TrimRight(base.EscapedPath(), "/") + rel.RawPath
	} else {
		u.RawPath = ""
	}
	u.RawQuery = rel.RawQuery
	return u.String(), nil
}

func (c *Client) send(ctx context.Context, req Request) (*http.Response, error) {
	u, err := c.URL(req.Path)
	if err != nil {
		return nil, err
	}
	if c.DryRun {
		return nil, c.writeDryRun(req, u)
	}
	idempotent := req.Idempotent || req.Method == http.MethodGet
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	for attempt := 0; ; attempt++ {
		hreq, err := http.NewRequestWithContext(ctx, req.Method, u, bytes.NewReader(req.Body))
		if err != nil {
			return nil, err
		}
		if req.Body != nil {
			ct := req.ContentType
			if ct == "" {
				ct = "application/json"
			}
			hreq.Header.Set("Content-Type", ct)
		}
		for k, v := range req.Header {
			hreq.Header.Set(k, v)
		}
		if c.UserAgent != "" {
			hreq.Header.Set("User-Agent", c.UserAgent)
		}
		if c.Authorize != nil {
			if err := c.Authorize(hreq); err != nil {
				return nil, err
			}
		}

		c.logf("→ %s %s", req.Method, redactURL(hreq.URL))
		start := time.Now()
		resp, err := httpClient.Do(hreq)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if idempotent && attempt < c.MaxRetries {
				wait := backoff(attempt, "")
				c.logf("  network error: %v; retrying in %s", err, wait)
				if err := sleep(ctx, wait); err != nil {
					return nil, err
				}
				continue
			}
			return nil, &NetworkError{Err: err, Retried: idempotent}
		}
		c.logf("← %d %s (%s)", resp.StatusCode, http.StatusText(resp.StatusCode), time.Since(start).Round(time.Millisecond))
		if resp.StatusCode < 400 {
			return resp, nil
		}

		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		apiErr := parseError(resp.StatusCode, resp.Header, raw)
		if attempt < c.MaxRetries && retryable(resp.StatusCode, idempotent) {
			wait := backoff(attempt, resp.Header.Get("Retry-After"))
			c.logf("  %s; retrying in %s", apiErr.Message, wait)
			if err := sleep(ctx, wait); err != nil {
				return nil, err
			}
			continue
		}
		return nil, apiErr
	}
}

func (c *Client) writeDryRun(req Request, u string) error {
	out := map[string]any{"dry_run": true, "method": req.Method, "url": u}
	if len(req.Header) > 0 {
		out["headers"] = req.Header
	}
	switch {
	case req.Body == nil:
	case json.Valid(req.Body):
		out["body"] = json.RawMessage(req.Body)
	default:
		out["body"] = fmt.Sprintf("<%d bytes of %s>", len(req.Body), req.ContentType)
	}
	w := c.DryRunOut
	if w == nil {
		w = io.Discard
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		return err
	}
	return ErrDryRun
}

func (c *Client) logf(format string, args ...any) {
	if c.Log != nil {
		fmt.Fprintf(c.Log, format+"\n", args...)
	}
}

// redactURL hides query values, which may carry an API key.
func redactURL(u *url.URL) string {
	if u.RawQuery == "" {
		return u.String()
	}
	v := *u
	q := v.Query()
	for k := range q {
		q.Set(k, "…")
	}
	v.RawQuery = q.Encode()
	return v.String()
}

// retryable reports whether a failed status may be retried. A 429 is
// rejected before any work starts, so it is always safe. Server errors are
// retried only for idempotent requests, because the server may have
// accepted the work.
func retryable(status int, idempotent bool) bool {
	if status == http.StatusTooManyRequests {
		return true
	}
	return status >= 500 && idempotent && status != http.StatusNotImplemented
}

func backoff(attempt int, retryAfter string) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && s >= 0 {
		return min(time.Duration(s)*time.Second, time.Minute)
	}
	return min(time.Second<<attempt, 20*time.Second)
}

// Sleep waits for d or until ctx ends.
func Sleep(ctx context.Context, d time.Duration) error { return sleep(ctx, d) }

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
