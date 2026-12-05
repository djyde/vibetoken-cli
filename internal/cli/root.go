// Package cli is the imgplug command line. Its commands and flags are fixed;
// provider files adapt them to each vendor at run time.
package cli

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/djyde/vibetoken-cli/internal/config"
	"github.com/djyde/vibetoken-cli/internal/engine"
	"github.com/djyde/vibetoken-cli/internal/httpx"
	"github.com/djyde/vibetoken-cli/internal/output"
	"github.com/djyde/vibetoken-cli/internal/provider"

	_ "github.com/djyde/vibetoken-cli/internal/protocols" // built-in protocols
)

// App holds one run of the CLI.
type App struct {
	Version string
	In      io.Reader
	Out     io.Writer
	Err     io.Writer
	// HTTP overrides the HTTP client, for tests.
	HTTP *http.Client

	cfg     *config.Config
	printer *output.Printer

	flagJSON         bool
	flagQuiet        bool
	flagVerbose      bool
	flagDryRun       bool
	flagProviderFile []string
	flagHTTPTimeout  time.Duration
	flagMaxRetries   int
}

// Execute runs the CLI and returns the process exit code.
func Execute(ctx context.Context, version string) int {
	a := &App{Version: version, In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
	return a.Run(ctx, os.Args[1:])
}

// Run runs the CLI with args.
func (a *App) Run(ctx context.Context, args []string) int {
	root := a.newRoot()
	root.SetArgs(args)
	root.SetIn(a.In)
	root.SetOut(a.Out)
	root.SetErr(a.Err)
	if err := root.ExecuteContext(ctx); err != nil {
		return a.reportError(err)
	}
	return ExitOK
}

func (a *App) newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   config.App,
		Short: "Generate images, video, and speech with any provider",
		Long: config.App + ` generates images, video, and speech through providers. The commands
and flags are the same for every provider; each provider is a TOML file
that adapts them to one vendor's API.

  ` + config.App + ` provider add vibetoken                 # install a provider
  ` + config.App + ` provider login vibetoken               # save its API key
  ` + config.App + ` image -m vibetoken:bytedance/seedream-5.0-flash "a red apple"

Scripts and AI agents: pass --json for JSON on stdout and errors on stderr.
Exit codes: 0 ok, 1 error, 2 usage, 3 auth, 4 not found, 5 rate limited,
6 insufficient credits, 7 generation failed, 8 wait timed out, 9 network,
130 interrupted.`,
		SilenceUsage:      true,
		SilenceErrors:     true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error { return a.setup() },
		Version:           a.Version,
	}
	pf := root.PersistentFlags()
	pf.BoolVar(&a.flagJSON, "json", false, "print results as JSON")
	pf.BoolVarP(&a.flagQuiet, "quiet", "q", false, "hide progress messages")
	pf.BoolVarP(&a.flagVerbose, "verbose", "v", false, "log each HTTP request to stderr")
	pf.BoolVar(&a.flagDryRun, "dry-run", false, "print the request instead of sending it")
	pf.StringArrayVar(&a.flagProviderFile, "provider-file", nil, "use this provider file in place of the installed one with the same name (repeatable)")
	pf.DurationVar(&a.flagHTTPTimeout, "http-timeout", 10*time.Minute, "timeout for one HTTP request")
	pf.IntVar(&a.flagMaxRetries, "max-retries", 2, "retries for rate limits, and for errors on requests that are safe to repeat")

	root.AddGroup(&cobra.Group{ID: "gen", Title: "Generate:"}, &cobra.Group{ID: "manage", Title: "Manage:"})
	for _, c := range a.newGenCmds() {
		c.GroupID = "gen"
		root.AddCommand(c)
	}
	for _, c := range []*cobra.Command{a.newProviderCmd(), a.newModelsCmd(), a.newTaskCmd(), a.newBalanceCmd()} {
		c.GroupID = "manage"
		root.AddCommand(c)
	}
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			fmt.Fprintln(a.Out, config.App, a.Version)
			return nil
		},
	})
	return root
}

func (a *App) setup() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	a.cfg = cfg
	format := output.Text
	if a.flagJSON {
		format = output.JSON
	}
	a.printer = &output.Printer{Format: format, Out: a.Out, Err: a.Err, Quiet: a.flagQuiet}
	return nil
}

// providers loads the installed provider files and any --provider-file.
func (a *App) providers() (provider.Set, error) {
	dir, err := config.ProvidersDir()
	if err != nil {
		return nil, err
	}
	set, err := provider.LoadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, f := range a.flagProviderFile {
		p, err := provider.ReadFile(f)
		if err != nil {
			return nil, usageErr(err)
		}
		set[p.Name] = p
	}
	return set, nil
}

// engine builds the engine for a provider. needKey requires an API key
// unless this is a dry run.
func (a *App) engine(name string, needKey bool) (*engine.Engine, error) {
	set, err := a.providers()
	if err != nil {
		return nil, err
	}
	if _, ok := set[name]; !ok {
		return nil, usagef("provider %q is not installed; install it with: %s provider add %s", name, config.App, name)
	}
	p, err := set.Resolve(name)
	if err != nil {
		return nil, err
	}
	base, err := p.HostURL(a.cfg.Hosts[name])
	if err != nil {
		return nil, usageErr(err)
	}
	key, _ := a.cfg.Key(name, p.Auth.Env)
	e := &engine.Engine{Provider: p}
	if needKey {
		if err := a.requireKey(e); err != nil {
			return nil, err
		}
	}
	c := &httpx.Client{
		BaseURL:    base,
		Authorize:  authorizer(p.Auth, key),
		UserAgent:  config.App + "/" + a.Version,
		HTTP:       a.HTTP,
		MaxRetries: max(a.flagMaxRetries, 0),
		DryRun:     a.flagDryRun,
		DryRunOut:  a.Out,
	}
	if c.HTTP == nil {
		c.HTTP = &http.Client{Timeout: a.flagHTTPTimeout}
	}
	if a.flagVerbose {
		c.Log = a.Err
	}
	cache, err := config.CacheDir(name)
	if err != nil {
		return nil, err
	}
	e.Client, e.CacheDir, e.Warn = c, cache, a.printer.Infof
	return e, nil
}

// requireKey fails unless the provider has an API key or this is a dry run.
func (a *App) requireKey(e *engine.Engine) error {
	name := e.Provider.Name
	if key, _ := a.cfg.Key(name, e.Provider.Auth.Env); key != "" || a.flagDryRun {
		return nil
	}
	return &authError{fmt.Sprintf("no API key for %s: run `%s provider login %s` or set $%s", name, config.App, name, config.KeyEnv(name))}
}

func authorizer(auth provider.Auth, key string) func(*http.Request) error {
	return func(r *http.Request) error {
		if key == "" {
			return nil
		}
		switch auth.Type {
		case "", "bearer":
			r.Header.Set("Authorization", "Bearer "+key)
		case "header":
			r.Header.Set(auth.Header, key)
		case "query":
			q := r.URL.Query()
			q.Set(auth.Query, key)
			r.URL.RawQuery = q.Encode()
		default:
			return fmt.Errorf("unknown auth type %q", auth.Type)
		}
		return nil
	}
}

// splitModel splits "provider:model", falling back to the default provider.
func (a *App) splitModel(ref string) (prov, model string, err error) {
	if p, m, ok := strings.Cut(ref, ":"); ok && p != "" && m != "" {
		return p, m, nil
	}
	if a.cfg.DefaultProvider == "" {
		return "", "", usagef("-m %q needs a provider, as in -m vibetoken:%s, or set one with: %s provider default <name>", ref, ref, config.App)
	}
	return a.cfg.DefaultProvider, ref, nil
}

func (a *App) stdinIsTerminal() bool {
	f, ok := a.In.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func (a *App) stderrIsTerminal() bool {
	f, ok := a.Err.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}
