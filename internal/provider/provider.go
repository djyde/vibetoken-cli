// Package provider parses provider files: TOML documents that describe how
// to call one vendor's API. See docs/providers.md for the format.
package provider

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// SchemaVersion is the provider file format this build reads.
const SchemaVersion = 1

// Provider is one vendor.
type Provider struct {
	Schema   int               `toml:"schema"`
	Extends  string            `toml:"extends"`
	Name     string            `toml:"name"`
	Title    string            `toml:"title"`
	BaseURL  string            `toml:"base_url"`
	Currency string            `toml:"currency"`
	Hosts    map[string]string `toml:"hosts"`
	Auth     Auth              `toml:"auth"`
	APIs     map[string]*API   `toml:"apis"`
	Models   []Model           `toml:"models"`
	Catalog  *Catalog          `toml:"catalog"`
	Balance  *Balance          `toml:"balance"`

	// Path is the file the provider was read from.
	Path string `toml:"-"`
}

// Auth says how requests carry the API key.
type Auth struct {
	Type   string `toml:"type"`   // bearer (default), header, or query
	Header string `toml:"header"` // header name for type header
	Query  string `toml:"query"`  // parameter name for type query
	KeyURL string `toml:"key_url"`
	Env    string `toml:"env"` // extra environment variable that holds the key
}

// API is one request shape: how to submit, how to poll, and where the result
// is in the response. An API without Poll is synchronous.
type API struct {
	Submit      string `toml:"submit"` // "POST /path", a template
	Poll        string `toml:"poll"`   // "GET /path/{{.ID}}", a template
	PollEvery   string `toml:"poll_every"`
	Body        string `toml:"body"`        // JSON body template
	Media       string `toml:"media"`       // "url": only public URLs are accepted
	Idempotency string `toml:"idempotency"` // header name, when the API deduplicates submits
	Result      Result `toml:"result"`
}

// Result says where values are in a submit or poll response.
type Result struct {
	ID            string   `toml:"id"`
	Status        string   `toml:"status"`
	Done          []string `toml:"done"`
	Failed        []string `toml:"failed"`
	Outputs       string   `toml:"outputs"`        // path to result URLs
	OutputsBase64 string   `toml:"outputs_base64"` // path to base64 file data
	Error         string   `toml:"error"`
	Cost          string   `toml:"cost"`
}

// Model is one model and how to call it.
type Model struct {
	ID       string            `toml:"id" json:"id"`
	Kind     string            `toml:"kind" json:"kind"`
	API      string            `toml:"api" json:"api"`
	Supports map[string]any    `toml:"supports" json:"supports,omitempty"`
	Fields   map[string]string `toml:"fields" json:"fields,omitempty"`
}

// Catalog fetches the model list from the vendor.
type Catalog struct {
	Get    string            `toml:"get"`
	Items  string            `toml:"items"` // path to the array of models; empty when the response is the array
	ID     string            `toml:"id"`    // path to the id in an item (default "id")
	Kind   string            `toml:"kind"`  // path to the vendor's modality in an item
	Kinds  map[string]string `toml:"kinds"` // vendor modality to our kind, when they differ
	APIs   map[string]string `toml:"apis"`  // our kind to API name; models of other kinds are skipped
	Cache  string            `toml:"cache"`
	Detail *Detail           `toml:"detail"`
}

// Detail fetches one model's parameters and translates them, with Template,
// into {"supports": {...}, "fields": {...}}.
type Detail struct {
	Get      string `toml:"get"`
	Cache    string `toml:"cache"`
	Template string `toml:"template"`
}

// Balance reads the account balance.
type Balance struct {
	Get      string `toml:"get"`
	Amount   string `toml:"amount"`
	Currency string `toml:"currency"`
}

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Parse reads one provider file without resolving extends.
func Parse(data []byte, path string) (*Provider, error) {
	var p Provider
	md, err := toml.Decode(string(data), &p)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if keys := md.Undecoded(); len(keys) > 0 {
		var names []string
		for _, k := range keys {
			// supports and fields are free-form maps.
			if s := k.String(); !strings.Contains(s, ".supports.") && !strings.Contains(s, ".fields.") {
				names = append(names, s)
			}
		}
		if len(names) > 0 {
			return nil, fmt.Errorf("%s: unknown keys: %s", path, strings.Join(names, ", "))
		}
	}
	p.Path = path
	if p.Schema != SchemaVersion {
		return nil, fmt.Errorf("%s: schema = %d, but this build reads schema = %d", path, p.Schema, SchemaVersion)
	}
	if !nameRE.MatchString(p.Name) {
		return nil, fmt.Errorf("%s: name %q must be lowercase letters, digits, and dashes", path, p.Name)
	}
	return &p, nil
}

// ReadFile parses the provider file at path.
func ReadFile(path string) (*Provider, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b, path)
}

// Set is a group of providers by name.
type Set map[string]*Provider

// LoadDir reads every *.toml file in dir. A missing dir is an empty set.
func LoadDir(dir string) (Set, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.toml"))
	if err != nil {
		return nil, err
	}
	s := Set{}
	for _, f := range files {
		p, err := ReadFile(f)
		if err != nil {
			return nil, err
		}
		s[p.Name] = p
	}
	return s, nil
}

// Resolve returns the named provider with its extends chain merged in.
func (s Set) Resolve(name string) (*Provider, error) {
	seen := map[string]bool{}
	var walk func(string) (*Provider, error)
	walk = func(n string) (*Provider, error) {
		p, ok := s[n]
		if !ok {
			return nil, fmt.Errorf("provider %q is not installed", n)
		}
		if seen[n] {
			return nil, fmt.Errorf("provider %q extends itself", n)
		}
		seen[n] = true
		if p.Extends == "" {
			return p, nil
		}
		parent, err := walk(p.Extends)
		if err != nil {
			return nil, fmt.Errorf("%s extends %s: %w", n, p.Extends, err)
		}
		return merge(parent, p), nil
	}
	p, err := walk(name)
	if err != nil {
		return nil, err
	}
	if p.BaseURL == "" {
		return nil, fmt.Errorf("%s: base_url is required", p.Path)
	}
	return p, nil
}

// Names returns the provider names in order.
func (s Set) Names() []string {
	names := make([]string, 0, len(s))
	for n := range s {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// merge returns parent with child's settings applied on top.
func merge(parent, child *Provider) *Provider {
	p := *parent
	p.Extends = ""
	p.Name, p.Path = child.Name, child.Path
	p.Title = pick(child.Title, parent.Title)
	p.BaseURL = pick(child.BaseURL, parent.BaseURL)
	p.Currency = pick(child.Currency, parent.Currency)
	p.Auth = Auth{
		Type:   pick(child.Auth.Type, parent.Auth.Type),
		Header: pick(child.Auth.Header, parent.Auth.Header),
		Query:  pick(child.Auth.Query, parent.Auth.Query),
		KeyURL: pick(child.Auth.KeyURL, parent.Auth.KeyURL),
		Env:    pick(child.Auth.Env, parent.Auth.Env),
	}
	if child.Hosts != nil {
		p.Hosts = child.Hosts
	}
	if len(child.APIs) > 0 {
		p.APIs = map[string]*API{}
		for k, v := range parent.APIs {
			p.APIs[k] = v
		}
		for k, v := range child.APIs {
			p.APIs[k] = v
		}
	}
	if len(child.Models) > 0 {
		byID := map[string]int{}
		p.Models = append([]Model(nil), parent.Models...)
		for i, m := range p.Models {
			byID[m.ID] = i
		}
		for _, m := range child.Models {
			if i, ok := byID[m.ID]; ok {
				p.Models[i] = m
			} else {
				p.Models = append(p.Models, m)
			}
		}
	}
	if child.Catalog != nil {
		p.Catalog = child.Catalog
	}
	if child.Balance != nil {
		p.Balance = child.Balance
	}
	return &p
}

func pick(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// FindModel returns the model declared in the file with id, or nil.
func (p *Provider) FindModel(id string) *Model {
	for i := range p.Models {
		if p.Models[i].ID == id {
			return &p.Models[i]
		}
	}
	return nil
}

// ErrNoHost reports an unknown host name.
var ErrNoHost = errors.New("unknown host")

// HostURL returns the base URL for a named host; "" or "default" is base_url.
func (p *Provider) HostURL(host string) (string, error) {
	if host == "" || host == "default" {
		return p.BaseURL, nil
	}
	if u, ok := p.Hosts[host]; ok {
		return u, nil
	}
	return "", fmt.Errorf("%w %q for %s (hosts: default %s)", ErrNoHost, host, p.Name, strings.Join(p.HostNames(), " "))
}

// HostNames returns the alternative host names in order.
func (p *Provider) HostNames() []string {
	var names []string
	for n := range p.Hosts {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// DisplayName is the title, or the name when there is no title.
func (p *Provider) DisplayName() string { return pick(p.Title, p.Name) }
