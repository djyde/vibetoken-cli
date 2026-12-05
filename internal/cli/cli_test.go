package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/zalando/go-keyring"
)

// Tests use an in-memory keyring, never the real system keychain.
func TestMain(m *testing.M) {
	keyring.MockInit()
	os.Exit(m.Run())
}

// fakeVendor is a made-up vendor API: an async task API with its own field
// names, and a Gemini-compatible endpoint for the built-in protocol.
type fakeVendor struct {
	mu       sync.Mutex
	bodies   []map[string]any
	pollPath []string
	polls    int
	mediaHdr string
}

func (f *fakeVendor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == "/media/a.png" {
		f.mediaHdr = r.Header.Get("Authorization")
		io.WriteString(w, "PNG")
		return
	}
	if r.Header.Get("Authorization") != "Bearer k-test" {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"error":"bad key"}`)
		return
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/gen":
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.bodies = append(f.bodies, body)
		// An id with a space and a slash must be escaped in the poll path.
		io.WriteString(w, `{"task_id":"t 1/2"}`)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/gen/"):
		f.pollPath = append(f.pollPath, r.URL.EscapedPath())
		f.polls++
		last := f.bodies[len(f.bodies)-1]
		switch {
		case f.polls == 1:
			io.WriteString(w, `{"task":{"state":"run"}}`)
		case last["prompt"] == "fail":
			io.WriteString(w, `{"task":{"state":"bad","err":"content policy"}}`)
		default:
			io.WriteString(w, `{"task":{"state":"ok","cost":0.5,"files":[{"url":"http://`+r.Host+`/media/a.png"}]}}`)
		}
	case r.Method == http.MethodPost && r.URL.Path == "/v1beta/models/gem:generateContent":
		io.WriteString(w, `{"candidates":[{"content":{"parts":[
			{"thought":true,"inlineData":{"mimeType":"image/png","data":"eA=="}},
			{"inlineData":{"mimeType":"image/png","data":"aGk="}}]}}]}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

const fakeProvider = `schema = 1
name = "fake"
base_url = "BASE"
currency = "USD"

[apis.gen]
submit = "POST /gen"
poll = "GET /gen/{{.ID}}"
poll_every = "10ms"
body = '''
{
  "model": {{json .Model}},
  "prompt": {{json .Prompt}},
  "ar": {{json .Aspect}},
  "seed": {{json .Seed}},
  {{with .Refs}}"imgs": [{{range .}}{{json (or .URL .Base64)}},{{end}}],{{end}}
}
'''

[apis.gen.result]
id = "task_id"
status = "task.state"
done = ["ok"]
failed = ["bad"]
outputs = "task.files[].url"
error = "task.err"
cost = "task.cost"

[[models]]
id = "m/1"
kind = "image"
api = "gen"
supports = { aspect = ["1:1", "16:9"], ref = 1 }

[[models]]
id = "gem"
kind = "image"
api = "gemini"
`

func setup(t *testing.T) (*fakeVendor, string) {
	t.Helper()
	f := &fakeVendor{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	t.Setenv("IMGPLUG_CONFIG_DIR", dir)
	t.Setenv("IMGPLUG_FAKE_KEY", "k-test")
	if err := os.MkdirAll(filepath.Join(dir, "providers"), 0o700); err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(fakeProvider, "BASE", srv.URL, 1)
	if err := os.WriteFile(filepath.Join(dir, "providers", "fake.toml"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return f, dir
}

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	a := &App{Version: "test", In: strings.NewReader(""), Out: &out, Err: &errb}
	code = a.Run(context.Background(), args)
	return code, out.String(), errb.String()
}

func TestTemplateProviderAsyncTask(t *testing.T) {
	f, dir := setup(t)
	ref := filepath.Join(dir, "ref.png")
	os.WriteFile(ref, []byte("REF"), 0o600)
	outDir := filepath.Join(dir, "out")

	code, stdout, stderr := run(t, "image", "-m", "fake:m/1", `a "quoted" apple`, "--aspect", "16:9", "--ref", ref, "-o", outDir, "--json")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	want := map[string]any{"model": "m/1", "prompt": `a "quoted" apple`, "ar": "16:9", "imgs": []any{base64.StdEncoding.EncodeToString([]byte("REF"))}}
	got, _ := json.Marshal(f.bodies[0])
	wantJSON, _ := json.Marshal(want)
	if string(got) != string(wantJSON) { // seed was not passed, so it must be absent
		t.Errorf("body = %s, want %s", got, wantJSON)
	}
	if f.pollPath[0] != "/gen/t%201%2F2" {
		t.Errorf("poll path = %s", f.pollPath[0])
	}
	if f.mediaHdr != "" {
		t.Errorf("result download sent credentials: %q", f.mediaHdr)
	}
	var task struct {
		Status string
		Cost   struct {
			Amount   float64
			Currency string
		}
		Outputs []struct{ File string }
	}
	if err := json.Unmarshal([]byte(stdout), &task); err != nil {
		t.Fatalf("%v: %s", err, stdout)
	}
	if task.Status != "succeeded" || task.Cost.Amount != 0.5 || task.Cost.Currency != "USD" || len(task.Outputs) != 1 {
		t.Fatalf("task = %+v", task)
	}
	if b, _ := os.ReadFile(task.Outputs[0].File); string(b) != "PNG" {
		t.Errorf("saved file = %q", b)
	}
}

func TestFailedTaskExitCode(t *testing.T) {
	setup(t)
	code, _, stderr := run(t, "image", "-m", "fake:m/1", "fail")
	if code != ExitGenerationFailed || !strings.Contains(stderr, "content policy") {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
}

func TestUnsupportedParamsAreRejectedBeforeSending(t *testing.T) {
	f, _ := setup(t)
	for _, args := range [][]string{
		{"--aspect", "4:3"}, // value not listed
		{"--seed", "1"},     // flag not supported
		{"--ref", "https://x/a", "--ref", "https://x/b"}, // too many files
	} {
		code, _, stderr := run(t, append([]string{"image", "-m", "fake:m/1", "p"}, args...)...)
		if code != ExitUsage {
			t.Errorf("%v: exit %d\n%s", args, code, stderr)
		}
	}
	if code, _, _ := run(t, "video", "-m", "fake:m/1", "p"); code != ExitUsage {
		t.Errorf("image model as video: exit %d", code)
	}
	if len(f.bodies) != 0 {
		t.Errorf("sent %d requests", len(f.bodies))
	}
}

func TestBuiltinGeminiSavesInlineImage(t *testing.T) {
	_, dir := setup(t)
	outFile := filepath.Join(dir, "cat.png")
	code, _, stderr := run(t, "image", "-m", "fake:gem", "a cat", "-o", outFile)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	if b, _ := os.ReadFile(outFile); string(b) != "hi" { // the thought image is skipped
		t.Errorf("saved %q", b)
	}
}

// Every official provider file must install, resolve, and render a request.
func TestOfficialProvidersRender(t *testing.T) {
	t.Setenv("IMGPLUG_CONFIG_DIR", t.TempDir())
	for _, n := range officialNames() {
		if code, _, stderr := run(t, "provider", "add", n); code != 0 {
			t.Fatalf("add %s: exit %d\n%s", n, code, stderr)
		}
	}
	for _, c := range [][]string{
		{"image", "-m", "grsai:nano-banana-2.1", "p", "--aspect", "16:9", "--ref", "https://x/a.png"},
		{"video", "-m", "laozhang:MiniMax-H3", "p", "--resolution", "768p", "--duration", "5", "--first-frame", "https://x/f.png"},
		{"image", "-m", "laozhang:gemini-nano-banana-2.1", "p", "--size", "2K"},
	} {
		code, stdout, stderr := run(t, append(c, "--dry-run")...)
		if code != 0 || !strings.Contains(stdout, `"dry_run": true`) {
			t.Errorf("%v: exit %d\n%s%s", c, code, stdout, stderr)
		}
	}
}
