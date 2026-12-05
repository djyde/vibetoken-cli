// Package tmpl renders provider templates and reads values out of JSON
// responses.
//
// Request bodies are Go text/template output parsed as HuJSON, so a range
// loop may leave a trailing comma and authors may add // comments. Values go
// through the json function, which escapes strings, keeps numbers and
// booleans typed, and turns empty values into null. Every null field is then
// removed, so parameters the user did not pass are never sent.
package tmpl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"text/template"

	"github.com/tailscale/hujson"
)

var funcs = template.FuncMap{
	"json":     toJSON,
	"upper":    strings.ToUpper,
	"lower":    strings.ToLower,
	"default":  defaultValue,
	"urlquery": url.QueryEscape,
}

// Funcs lists the template functions, for documentation and tests.
func Funcs() []string {
	return []string{"json", "upper", "lower", "default", "urlquery"}
}

// toJSON encodes v as JSON. nil, nil pointers, and empty strings become null.
func toJSON(v any) (string, error) {
	rv := reflect.ValueOf(v)
	for rv.IsValid() && (rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface) {
		if rv.IsNil() {
			return "null", nil
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() || (rv.Kind() == reflect.String && rv.Len() == 0) ||
		((rv.Kind() == reflect.Slice || rv.Kind() == reflect.Map) && rv.IsNil()) {
		return "null", nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(rv.Interface()); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// defaultValue returns v, or def when v is empty: {{default "x" .Value}}.
func defaultValue(def, v any) any {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || rv.IsZero() {
		return def
	}
	return v
}

func execute(name, src string, data any) ([]byte, error) {
	t, err := template.New(name).Funcs(funcs).Parse(src)
	if err != nil {
		return nil, fmt.Errorf("template %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("template %s: %w", name, err)
	}
	return buf.Bytes(), nil
}

// String renders a one-line template, such as "POST /v1/{{.Kind}}s".
func String(name, src string, data any) (string, error) {
	b, err := execute(name, src, data)
	return strings.TrimSpace(string(b)), err
}

// JSON renders a body template and returns compact JSON with null fields
// removed.
func JSON(name, src string, data any) (json.RawMessage, error) {
	b, err := execute(name, src, data)
	if err != nil {
		return nil, err
	}
	std, err := hujson.Standardize(b)
	if err != nil {
		return nil, fmt.Errorf("template %s did not render valid JSON: %w\n%s", name, err, numberLines(b))
	}
	v, err := Decode(std)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(dropNulls(v)); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}

// Decode parses JSON, keeping numbers exact.
func Decode(b []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

func dropNulls(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if e == nil {
				delete(x, k)
			} else {
				x[k] = dropNulls(e)
			}
		}
	case []any:
		out := x[:0]
		for _, e := range x {
			if e != nil {
				out = append(out, dropNulls(e))
			}
		}
		return out
	}
	return v
}

func numberLines(b []byte) string {
	var sb strings.Builder
	for i, line := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		fmt.Fprintf(&sb, "%4d | %s\n", i+1, line)
	}
	return sb.String()
}

// Extract returns every non-null value at path in v. Path segments are
// separated by dots; a segment ending in [] steps into each element of an
// array, as in "data[].url" or "task.content.url". An empty path returns v.
func Extract(v any, path string) []any {
	cur := []any{v}
	if path == "" {
		return cur
	}
	for _, seg := range strings.Split(path, ".") {
		each := strings.HasSuffix(seg, "[]")
		key := strings.TrimSuffix(seg, "[]")
		var next []any
		for _, c := range cur {
			x := c
			if key != "" {
				m, ok := c.(map[string]any)
				if !ok {
					continue
				}
				if x, ok = m[key]; !ok || x == nil {
					continue
				}
			}
			if !each {
				next = append(next, x)
				continue
			}
			arr, _ := x.([]any)
			for _, e := range arr {
				if e != nil {
					next = append(next, e)
				}
			}
		}
		cur = next
	}
	return cur
}

// First returns the first value at path, or nil.
func First(v any, path string) any {
	if all := Extract(v, path); len(all) > 0 {
		return all[0]
	}
	return nil
}

// Str returns the first value at path as text. Objects and arrays are
// returned as JSON.
func Str(v any, path string) string { return Text(First(v, path)) }

// Text formats a decoded JSON value as text.
func Text(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	case bool, float64, int, int64:
		return fmt.Sprint(x)
	}
	b, _ := json.Marshal(v)
	return string(b)
}
