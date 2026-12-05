package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/djyde/vibetoken-cli/internal/gen"
	"github.com/djyde/vibetoken-cli/internal/httpx"
	"github.com/djyde/vibetoken-cli/internal/provider"
	"github.com/djyde/vibetoken-cli/internal/tmpl"
)

const defaultCacheTTL = 24 * time.Hour

// Models lists the provider's models: the ones in the file, then the ones
// from its catalog that the file does not declare.
func (e *Engine) Models(ctx context.Context) ([]provider.Model, error) {
	models := append([]provider.Model(nil), e.Provider.Models...)
	if e.Provider.Catalog == nil {
		return models, nil
	}
	remote, err := e.catalog(ctx)
	if err != nil {
		return models, err
	}
	for _, m := range remote {
		if e.Provider.FindModel(m.ID) == nil {
			models = append(models, m)
		}
	}
	return models, nil
}

// Model finds a model and fills in its parameters from the catalog when the
// provider file does not declare them.
func (e *Engine) Model(ctx context.Context, id string) (*provider.Model, error) {
	var m *provider.Model
	if fm := e.Provider.FindModel(id); fm != nil {
		c := *fm
		m = &c
	} else if e.Provider.Catalog != nil {
		remote, err := e.catalog(ctx)
		if err != nil {
			return nil, err
		}
		for i := range remote {
			if remote[i].ID == id {
				m = &remote[i]
				break
			}
		}
	}
	if m == nil {
		return nil, usagef("%s has no model %q; list them with: models list --provider %s", e.Provider.Name, id, e.Provider.Name)
	}
	if !slices.Contains(gen.Kinds, m.Kind) {
		return nil, fmt.Errorf("%s: model %s has kind %q; want one of %v", e.Provider.Path, id, m.Kind, gen.Kinds)
	}
	if m.API == "" {
		return nil, fmt.Errorf("%s: model %s has no api", e.Provider.Path, id)
	}
	if c := e.Provider.Catalog; c != nil && c.Detail != nil && (m.Supports == nil || m.Fields == nil) {
		d, err := e.detail(ctx, id)
		if err != nil {
			e.warnf("could not read the parameters of %s:%s: %v", e.Provider.Name, id, err)
		} else {
			if m.Supports == nil {
				m.Supports = d.Supports
			}
			if m.Fields == nil {
				m.Fields = d.Fields
			}
		}
	}
	return m, nil
}

// ClearCache removes the provider's cached catalog.
func (e *Engine) ClearCache() error {
	if e.CacheDir == "" {
		return nil
	}
	return os.RemoveAll(e.CacheDir)
}

func (e *Engine) catalog(ctx context.Context) ([]provider.Model, error) {
	c := e.Provider.Catalog
	var models []provider.Model
	if e.cached("catalog.json", ttl(c.Cache), &models) {
		return models, nil
	}
	resp, err := e.reader().Do(ctx, httpx.Request{Method: http.MethodGet, Path: c.Get})
	if err != nil {
		return nil, fmt.Errorf("read the %s catalog: %w", e.Provider.Name, err)
	}
	v, err := tmpl.Decode(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("decode the %s catalog: %w", e.Provider.Name, err)
	}
	items := c.Items + "[]"
	if c.Items == "" {
		items = "[]"
	}
	idPath := c.ID
	if idPath == "" {
		idPath = "id"
	}
	for _, it := range tmpl.Extract(v, items) {
		id := tmpl.Str(it, idPath)
		kind := tmpl.Str(it, c.Kind)
		if k, ok := c.Kinds[kind]; ok {
			kind = k
		}
		api := c.APIs[kind]
		if id == "" || api == "" || !slices.Contains(gen.Kinds, kind) {
			continue
		}
		models = append(models, provider.Model{ID: id, Kind: kind, API: api})
	}
	e.store("catalog.json", models)
	return models, nil
}

type detailResult struct {
	Supports map[string]any    `json:"supports"`
	Fields   map[string]string `json:"fields"`
}

func (e *Engine) detail(ctx context.Context, id string) (*detailResult, error) {
	d := e.Provider.Catalog.Detail
	sum := sha256.Sum256([]byte(id))
	name := "detail-" + hex.EncodeToString(sum[:8]) + ".json"
	var out detailResult
	if e.cached(name, ttl(d.Cache), &out) {
		return &out, nil
	}
	path, err := tmpl.String("catalog.detail.get", d.Get, &gen.Input{ID: url.PathEscape(id), RawID: id})
	if err != nil {
		return nil, err
	}
	resp, err := e.reader().Do(ctx, httpx.Request{Method: http.MethodGet, Path: path})
	if err != nil {
		return nil, err
	}
	v, err := tmpl.Decode(resp.Body)
	if err != nil {
		return nil, err
	}
	b, err := tmpl.JSON("catalog.detail.template", d.Template, v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&out); err != nil {
		return nil, fmt.Errorf("catalog.detail.template must render {\"supports\": {...}, \"fields\": {...}}: %w", err)
	}
	e.store(name, out)
	return &out, nil
}

func ttl(s string) time.Duration {
	if d, err := time.ParseDuration(s); err == nil {
		return d
	}
	return defaultCacheTTL
}

func (e *Engine) cached(name string, maxAge time.Duration, out any) bool {
	if e.CacheDir == "" {
		return false
	}
	p := filepath.Join(e.CacheDir, name)
	fi, err := os.Stat(p)
	if err != nil || time.Since(fi.ModTime()) > maxAge {
		return false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	return dec.Decode(out) == nil
}

func (e *Engine) store(name string, v any) {
	if e.CacheDir == "" {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	if os.MkdirAll(e.CacheDir, 0o700) == nil {
		_ = os.WriteFile(filepath.Join(e.CacheDir, name), b, 0o600)
	}
}

// reader is the client for catalog reads, which run even in a dry run so
// that the model can be found and checked.
func (e *Engine) reader() *httpx.Client {
	c := *e.Client
	c.DryRun = false
	return &c
}
