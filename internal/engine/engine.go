// Package engine runs generations for one provider: it finds a model,
// checks the user's parameters against what the model supports, renders the
// provider's templates or calls a built-in protocol, and reads the result.
//
// Nothing here knows any vendor. Vendor differences live in provider files
// and in the built-in protocols registered with package gen.
package engine

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/djyde/vibetoken-cli/internal/gen"
	"github.com/djyde/vibetoken-cli/internal/httpx"
	"github.com/djyde/vibetoken-cli/internal/provider"
	"github.com/djyde/vibetoken-cli/internal/tmpl"
)

func usagef(format string, args ...any) error { return gen.Usagef(format, args...) }

// Engine calls one provider.
type Engine struct {
	Provider *provider.Provider
	Client   *httpx.Client
	// CacheDir holds this provider's catalog cache. Empty disables caching.
	CacheDir string
	// Warn, when set, receives notices such as a model without a
	// supports declaration.
	Warn func(format string, args ...any)
}

func (e *Engine) warnf(format string, args ...any) {
	if e.Warn != nil {
		e.Warn(format, args...)
	}
}

// Validate checks in against the model's API and supports declaration.
func (e *Engine) Validate(m *provider.Model, in *gen.Input) error {
	if m.Kind != in.Kind {
		return usagef("%s:%s is %s model; use `%s`", e.Provider.Name, m.ID, article(m.Kind), m.Kind)
	}
	given := in.Given()
	if p, ok := gen.Builtin(m.API); ok {
		for _, g := range given {
			if !slices.Contains(p.Params(), g.Name) {
				return usagef("%s:%s (API %s) cannot send %s", e.Provider.Name, m.ID, m.API, flag(g.Name))
			}
		}
	} else if a := e.Provider.APIs[m.API]; a != nil && a.Media == "url" {
		for _, md := range in.AllMedia() {
			if md.Local() {
				return usagef("%s:%s accepts only public URLs for input files, not %s", e.Provider.Name, m.ID, md.Path)
			}
		}
	}
	if m.Supports == nil {
		if len(given) > 0 {
			e.warnf("%s:%s does not declare its parameters; sending them unchecked", e.Provider.Name, m.ID)
		}
		return nil
	}
	for _, g := range given {
		decl, ok := m.Supports[g.Name]
		if !ok || decl == false {
			return usagef("%s:%s does not support %s%s", e.Provider.Name, m.ID, flag(g.Name), supportedHint(m))
		}
		if err := checkValue(g, decl); err != nil {
			return usagef("%s:%s: %s", e.Provider.Name, m.ID, err)
		}
		// Send the model's own spelling of a listed value, such as 720P.
		if list, ok := decl.([]any); ok {
			for _, v := range list {
				if s := tmpl.Text(v); strings.EqualFold(s, tmpl.Text(g.Value)) {
					in.SetString(g.Name, s)
				}
			}
		}
	}
	return nil
}

func flag(param string) string { return "--" + strings.ReplaceAll(param, "_", "-") }

func article(s string) string {
	if strings.ContainsRune("aeiou", rune(s[0])) {
		return "an " + s
	}
	return "a " + s
}

func supportedHint(m *provider.Model) string {
	var names []string
	for k, v := range m.Supports {
		if v != false {
			names = append(names, flag(k))
		}
	}
	if len(names) == 0 {
		return " (it takes only a prompt)"
	}
	slices.Sort(names)
	return " (it supports " + strings.Join(names, ", ") + ")"
}

// checkValue checks one value against a supports declaration: true, a list
// of allowed values, a "min..max" integer range, or a maximum file count.
func checkValue(g gen.ParamValue, decl any) error {
	text := tmpl.Text(g.Value)
	switch d := decl.(type) {
	case bool:
		return nil
	case []any:
		allowed := make([]string, len(d))
		for i, v := range d {
			allowed[i] = tmpl.Text(v)
		}
		if !slices.ContainsFunc(allowed, func(a string) bool { return strings.EqualFold(a, text) }) {
			return fmt.Errorf("%s %s is not supported; use one of: %s", flag(g.Name), text, strings.Join(allowed, ", "))
		}
	case string:
		if lo, hi, ok := strings.Cut(d, ".."); ok {
			n, err1 := strconv.ParseFloat(text, 64)
			l, err2 := strconv.ParseFloat(lo, 64)
			h, err3 := strconv.ParseFloat(hi, 64)
			if err1 != nil || err2 != nil || err3 != nil {
				return fmt.Errorf("%s %s: bad range %q in the provider file", flag(g.Name), text, d)
			}
			if n < l || n > h {
				return fmt.Errorf("%s must be from %s to %s, got %s", flag(g.Name), lo, hi, text)
			}
			return nil
		}
		if text != d {
			return fmt.Errorf("%s %s is not supported; use %s", flag(g.Name), text, d)
		}
	default:
		max, err := strconv.ParseFloat(tmpl.Text(decl), 64)
		if err != nil {
			return fmt.Errorf("%s: bad supports value %v in the provider file", flag(g.Name), decl)
		}
		n, _ := strconv.ParseFloat(text, 64)
		if n > max {
			return fmt.Errorf("%s takes at most %s files, got %s", flag(g.Name), tmpl.Text(decl), text)
		}
	}
	return nil
}

// Submit starts a generation. For a synchronous API the returned task is
// already finished.
func (e *Engine) Submit(ctx context.Context, m *provider.Model, in *gen.Input) (*gen.Task, error) {
	in.Model = m.ID
	in.Fields = m.Fields
	if p, ok := gen.Builtin(m.API); ok {
		t, err := p.Submit(ctx, e.Client, in)
		if t != nil {
			e.fill(t, m)
		}
		return t, err
	}
	a, err := e.api(m.API)
	if err != nil {
		return nil, err
	}
	method, path, err := e.line("submit", a.Submit, in)
	if err != nil {
		return nil, err
	}
	req := httpx.Request{Method: method, Path: path}
	if a.Body != "" {
		if req.Body, err = tmpl.JSON("body", a.Body, in); err != nil {
			return nil, err
		}
	}
	if a.Idempotency != "" {
		req.Header = map[string]string{a.Idempotency: uuid.NewString()}
		req.Idempotent = true
	}
	resp, err := e.Client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	t := &gen.Task{}
	e.fill(t, m)
	if err := e.read(a, resp, t, true); err != nil {
		return nil, err
	}
	return t, nil
}

// Poll fetches the current state of an unfinished task.
func (e *Engine) Poll(ctx context.Context, t *gen.Task) (*gen.Task, error) {
	if p, ok := gen.Builtin(t.API); ok {
		return p.Poll(ctx, e.Client, t)
	}
	a, err := e.api(t.API)
	if err != nil {
		return nil, err
	}
	if a.Poll == "" {
		return t, nil
	}
	in := &gen.Input{Kind: t.Kind, Model: t.Model, ID: url.PathEscape(t.RemoteID), RawID: t.RemoteID}
	method, path, err := e.line("poll", a.Poll, in)
	if err != nil {
		return nil, err
	}
	resp, err := e.Client.Do(ctx, httpx.Request{Method: method, Path: path, Idempotent: method == http.MethodGet})
	if err != nil {
		return nil, err
	}
	next := *t
	next.Outputs, next.Error, next.Cost = nil, "", nil
	if err := e.read(a, resp, &next, false); err != nil {
		return nil, err
	}
	return &next, nil
}

// PollInterval is how long to wait between polls of t.
func (e *Engine) PollInterval(t *gen.Task) time.Duration {
	if a := e.Provider.APIs[t.API]; a != nil && a.PollEvery != "" {
		if d, err := time.ParseDuration(a.PollEvery); err == nil && d > 0 {
			return d
		}
	}
	if t.Kind == gen.KindVideo {
		return 5 * time.Second
	}
	return 3 * time.Second
}

func (e *Engine) fill(t *gen.Task, m *provider.Model) {
	t.Provider, t.Model, t.Kind, t.API = e.Provider.Name, m.ID, m.Kind, m.API
	if t.Cost != nil && t.Cost.Currency == "" {
		t.Cost.Currency = e.Provider.Currency
	}
}

func (e *Engine) api(name string) (*provider.API, error) {
	a := e.Provider.APIs[name]
	if a == nil {
		return nil, fmt.Errorf("%s: model uses API %q, which is neither in [apis] nor built in (built in: %s)",
			e.Provider.Path, name, strings.Join(sorted(gen.BuiltinNames()), ", "))
	}
	return a, nil
}

func sorted(s []string) []string { slices.Sort(s); return s }

// line renders a "METHOD /path" template.
func (e *Engine) line(name, src string, in *gen.Input) (method, path string, err error) {
	s, err := tmpl.String(name, src, in)
	if err != nil {
		return "", "", err
	}
	method, path, ok := strings.Cut(s, " ")
	if !ok {
		return "", "", fmt.Errorf("%s: %s must be \"METHOD /path\", got %q", e.Provider.Path, name, s)
	}
	return strings.ToUpper(method), strings.TrimSpace(path), nil
}

// read fills t from a submit or poll response.
func (e *Engine) read(a *provider.API, resp *httpx.Response, t *gen.Task, submit bool) error {
	v, err := tmpl.Decode(resp.Body)
	if err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	r := a.Result
	async := a.Poll != ""
	if async && submit {
		if r.ID == "" {
			return fmt.Errorf("%s: an API with poll needs result.id", e.Provider.Path)
		}
		if t.RemoteID = tmpl.Str(v, r.ID); t.RemoteID == "" {
			return fmt.Errorf("no task id at %q in the response: %s", r.ID, short(resp.Body))
		}
	}
	status := tmpl.Str(v, r.Status)
	switch {
	case r.Status != "" && slices.Contains(r.Done, status):
		t.Status = gen.StatusSucceeded
	case r.Status != "" && slices.Contains(r.Failed, status):
		t.Status = gen.StatusFailed
	case async:
		t.Status = gen.StatusRunning
	default: // synchronous without a status field: judge by the output
		t.Status = gen.StatusSucceeded
	}
	if c := tmpl.First(v, r.Cost); c != nil {
		if f, err := strconv.ParseFloat(tmpl.Text(c), 64); err == nil {
			t.Cost = &gen.Cost{Amount: math.Round(f*1e8) / 1e8, Currency: e.Provider.Currency}
		}
	}
	if t.Status == gen.StatusSucceeded {
		t.Outputs = outputs(v, r)
		if len(t.Outputs) == 0 {
			if async && r.Status == "" {
				t.Status = gen.StatusRunning
				return nil
			}
			t.Status = gen.StatusFailed
			t.Error = firstNonEmpty(tmpl.Str(v, r.Error), "the response has no output: "+short(resp.Body))
		}
		return nil
	}
	if t.Status == gen.StatusFailed {
		t.Error = firstNonEmpty(tmpl.Str(v, r.Error), "status "+status)
	}
	return nil
}

func outputs(v any, r provider.Result) []gen.Output {
	var out []gen.Output
	if r.Outputs != "" {
		for _, u := range tmpl.Extract(v, r.Outputs) {
			if s := tmpl.Text(u); s != "" {
				out = append(out, gen.Output{URL: s})
			}
		}
	}
	if r.OutputsBase64 != "" {
		for _, d := range tmpl.Extract(v, r.OutputsBase64) {
			if o, ok := DecodeInline(tmpl.Text(d)); ok {
				out = append(out, o)
			}
		}
	}
	return out
}

// DecodeInline decodes base64 data or a data: URI into an output.
func DecodeInline(s string) (gen.Output, bool) {
	mime := ""
	if strings.HasPrefix(s, "data:") {
		head, payload, ok := strings.Cut(s, ",")
		if !ok {
			return gen.Output{}, false
		}
		mime = strings.TrimSuffix(strings.TrimPrefix(head, "data:"), ";base64")
		s = payload
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		if b, err = base64.RawStdEncoding.DecodeString(s); err != nil {
			return gen.Output{}, false
		}
	}
	if mime == "" {
		mime = http.DetectContentType(b)
	}
	return gen.Output{Data: b, MIME: mime}, true
}

func short(b []byte) string {
	s := string(bytes.TrimSpace(b))
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// Balance reads the account balance.
func (e *Engine) Balance(ctx context.Context) (amount, currency string, err error) {
	b := e.Provider.Balance
	if b == nil {
		return "", "", errors.ErrUnsupported
	}
	resp, err := e.Client.Do(ctx, httpx.Request{Method: http.MethodGet, Path: b.Get})
	if err != nil {
		return "", "", err
	}
	v, err := tmpl.Decode(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("decode balance: %w", err)
	}
	currency = e.Provider.Currency
	if b.Currency != "" {
		currency = firstNonEmpty(tmpl.Str(v, b.Currency), currency)
	}
	return tmpl.Str(v, b.Amount), currency, nil
}
