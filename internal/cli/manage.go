package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/djyde/vibetoken-cli/internal/config"
	"github.com/djyde/vibetoken-cli/internal/engine"
	"github.com/djyde/vibetoken-cli/internal/gen"
	"github.com/djyde/vibetoken-cli/internal/provider"
	"github.com/djyde/vibetoken-cli/internal/tmpl"
	"github.com/djyde/vibetoken-cli/providers"
)

func (a *App) newProviderCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "provider", Short: "Install providers and save their API keys"}

	add := &cobra.Command{
		Use:   "add <name|file|url>",
		Short: "Install a provider file",
		Long: `Install a provider file into the providers directory. A bare name installs
an official provider (` + strings.Join(officialNames(), ", ") + `); otherwise pass a
local .toml file or an https:// URL. Installing a provider that extends
another does not install the parent; add it too.`,
		Example: `  ` + config.App + ` provider add vibetoken
  ` + config.App + ` provider add ./my-provider.toml
  ` + config.App + ` provider add https://example.com/grsai.toml`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return a.addProvider(cmd.Context(), args[0]) },
	}

	list := &cobra.Command{
		Use:   "list",
		Short: "List installed providers",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			set, err := a.providers()
			if err != nil {
				return err
			}
			type row struct {
				Name     string `json:"name"`
				Title    string `json:"title"`
				BaseURL  string `json:"base_url"`
				Key      string `json:"key"`
				Default  bool   `json:"default"`
				Problems string `json:"error,omitempty"`
			}
			var rows []row
			for _, n := range set.Names() {
				r := row{Name: n, Default: n == a.cfg.DefaultProvider}
				p, err := set.Resolve(n)
				if err != nil {
					r.Problems = err.Error()
				} else {
					r.Title = p.DisplayName()
					r.BaseURL, _ = p.HostURL(a.cfg.Hosts[n])
					_, r.Key = a.cfg.Key(n, p.Auth.Env)
				}
				rows = append(rows, r)
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(rows)
			}
			if len(rows) == 0 {
				a.printer.Infof("no providers installed; try: %s provider add vibetoken", config.App)
				return nil
			}
			var table [][]string
			for _, r := range rows {
				name := r.Name
				if r.Default {
					name += " *"
				}
				key := r.Key
				if key == "" {
					key = "none"
				}
				table = append(table, []string{name, r.Title, r.BaseURL, key, r.Problems})
			}
			a.printer.Table([]string{"NAME", "TITLE", "BASE URL", "KEY", ""}, table)
			return nil
		},
	}

	remove := &cobra.Command{
		Use:   "remove <name>",
		Short: "Uninstall a provider and delete its saved key",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			dir, err := config.ProvidersDir()
			if err != nil {
				return err
			}
			p := filepath.Join(dir, args[0]+".toml")
			if err := os.Remove(p); errors.Is(err, os.ErrNotExist) {
				return usagef("provider %q is not installed", args[0])
			} else if err != nil {
				return err
			}
			if err := a.cfg.DeleteKey(args[0]); err != nil {
				return err
			}
			if cache, err := config.CacheDir(args[0]); err == nil {
				_ = os.RemoveAll(cache)
			}
			a.printer.Infof("removed %s", args[0])
			return nil
		},
	}

	var toFile bool
	login := &cobra.Command{
		Use:   "login <name>",
		Short: "Save a provider's API key",
		Long: `Save a provider's API key in the system keychain, or in the config file
(mode 0600) when there is none or --file is set. The key is read from a
hidden prompt, or from stdin when piped.

Keys are looked up in $IMGPLUG_<NAME>_KEY, then the provider's own variable
(auth.env), then the keychain, then the config file.`,
		Example: `  ` + config.App + ` provider login vibetoken
  echo "$KEY" | ` + config.App + ` provider login grsai`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			set, err := a.providers()
			if err != nil {
				return err
			}
			if _, ok := set[name]; !ok {
				return usagef("provider %q is not installed; install it with: %s provider add %s", name, config.App, name)
			}
			p, err := set.Resolve(name)
			if err != nil {
				return err
			}
			key, err := a.readKey(p)
			if err != nil {
				return err
			}
			where, err := a.cfg.SaveKey(name, key, toFile)
			if err != nil {
				return err
			}
			a.printer.Infof("saved the %s API key to %s", name, where)
			return nil
		},
	}
	login.Flags().BoolVar(&toFile, "file", false, "save to the config file instead of the keychain")

	logout := &cobra.Command{
		Use:   "logout <name>",
		Short: "Delete a provider's saved API key",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := a.cfg.DeleteKey(args[0]); err != nil {
				return err
			}
			a.printer.Infof("deleted the saved %s API key", args[0])
			return nil
		},
	}

	def := &cobra.Command{
		Use:   "default <name>",
		Short: "Use this provider when -m names only a model",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if _, err := a.engine(args[0], false); err != nil {
				return err
			}
			a.cfg.DefaultProvider = args[0]
			return a.cfg.Save()
		},
	}

	host := &cobra.Command{
		Use:   "host <name> [host]",
		Short: "Show or pick a provider's host, such as a regional one",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(_ *cobra.Command, args []string) error {
			e, err := a.engine(args[0], false)
			if err != nil {
				return err
			}
			p := e.Provider
			if len(args) == 1 {
				cur := a.cfg.Hosts[p.Name]
				for _, h := range append([]string{"default"}, p.HostNames()...) {
					u, _ := p.HostURL(h)
					mark := " "
					if h == cur || (cur == "" && h == "default") {
						mark = "*"
					}
					fmt.Fprintf(a.Out, "%s %-8s %s\n", mark, h, u)
				}
				return nil
			}
			if _, err := p.HostURL(args[1]); err != nil {
				return usageErr(err)
			}
			if a.cfg.Hosts == nil {
				a.cfg.Hosts = map[string]string{}
			}
			if args[1] == "default" {
				delete(a.cfg.Hosts, p.Name)
			} else {
				a.cfg.Hosts[p.Name] = args[1]
			}
			return a.cfg.Save()
		},
	}

	cmd.AddCommand(add, list, remove, login, logout, def, host)
	return cmd
}

func officialNames() []string {
	entries, _ := providers.Files.ReadDir(".")
	var names []string
	for _, e := range entries {
		names = append(names, strings.TrimSuffix(e.Name(), ".toml"))
	}
	return names
}

func (a *App) addProvider(ctx context.Context, src string) error {
	var data []byte
	var err error
	switch {
	case strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "http://"):
		req, rerr := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
		if rerr != nil {
			return usageErr(rerr)
		}
		hc := a.HTTP
		if hc == nil {
			hc = http.DefaultClient
		}
		resp, rerr := hc.Do(req)
		if rerr != nil {
			return rerr
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("download %s: HTTP %d", src, resp.StatusCode)
		}
		data, err = io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	case strings.HasSuffix(src, ".toml") || strings.ContainsRune(src, os.PathSeparator):
		data, err = os.ReadFile(src)
	default:
		data, err = providers.Files.ReadFile(src + ".toml")
		if err != nil {
			return usagef("no official provider %q (official: %s); pass a .toml file or URL instead", src, strings.Join(officialNames(), ", "))
		}
	}
	if err != nil {
		return err
	}
	p, err := provider.Parse(data, src)
	if err != nil {
		return usageErr(err)
	}
	dir, err := config.ProvidersDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, p.Name+".toml"), data, 0o600); err != nil {
		return err
	}
	if cache, err := config.CacheDir(p.Name); err == nil {
		_ = os.RemoveAll(cache)
	}
	a.printer.Infof("installed %s", p.Name)
	if p.Extends != "" {
		if set, _ := a.providers(); set[p.Extends] == nil {
			a.printer.Infof("%s extends %s; install it too: %s provider add %s", p.Name, p.Extends, config.App, p.Extends)
		}
	}
	if a.cfg.DefaultProvider == "" {
		a.cfg.DefaultProvider = p.Name
		if err := a.cfg.Save(); err != nil {
			return err
		}
	}
	a.printer.Infof("next: %s provider login %s", config.App, p.Name)
	return nil
}

func (a *App) readKey(p *provider.Provider) (string, error) {
	var key string
	if f, ok := a.In.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		hint := ""
		if p.Auth.KeyURL != "" {
			hint = " from " + p.Auth.KeyURL
		}
		fmt.Fprintf(a.Err, "Paste your %s API key%s (input is hidden): ", p.DisplayName(), hint)
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(a.Err)
		if err != nil {
			return "", err
		}
		key = string(b)
	} else {
		b, err := io.ReadAll(io.LimitReader(a.In, 8192))
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		key = string(b)
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return "", usagef("no API key given")
	}
	return key, nil
}

func (a *App) newModelsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "models", Short: "List models and what they support"}

	var provName, kind string
	list := &cobra.Command{
		Use:   "list",
		Short: "List the models of installed providers",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			set, err := a.providers()
			if err != nil {
				return err
			}
			names := set.Names()
			if provName != "" {
				names = []string{provName}
			}
			type row struct {
				Model string `json:"model"`
				Kind  string `json:"kind"`
				API   string `json:"api"`
			}
			var rows []row
			for _, n := range names {
				e, err := a.engine(n, false)
				if err != nil {
					return err
				}
				models, err := e.Models(cmd.Context())
				if err != nil {
					a.printer.Infof("warning: %v", err)
				}
				for _, m := range models {
					if kind == "" || m.Kind == kind {
						rows = append(rows, row{n + ":" + m.ID, m.Kind, m.API})
					}
				}
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(rows)
			}
			var table [][]string
			for _, r := range rows {
				table = append(table, []string{r.Model, r.Kind, r.API})
			}
			a.printer.Table([]string{"MODEL", "KIND", "API"}, table)
			return nil
		},
	}
	list.Flags().StringVar(&provName, "provider", "", "only this provider")
	list.Flags().StringVar(&kind, "kind", "", "only this kind: image, video, or speech")

	show := &cobra.Command{
		Use:     "show <provider:model>",
		Short:   "Show which flags a model supports",
		Example: `  ` + config.App + ` models show vibetoken:bytedance/seedance-2-t2v`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			prov, id, err := a.splitModel(args[0])
			if err != nil {
				return err
			}
			e, err := a.engine(prov, false)
			if err != nil {
				return err
			}
			m, err := e.Model(cmd.Context(), id)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(m)
			}
			a.printer.KV([][2]string{{"model", prov + ":" + m.ID}, {"kind", m.Kind}, {"api", m.API}})
			if m.Supports == nil {
				fmt.Fprintln(a.Out, "supports: not declared; flags are sent unchecked")
				return nil
			}
			var keys []string
			for k := range m.Supports {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			var table [][]string
			for _, k := range keys {
				table = append(table, []string{"--" + strings.ReplaceAll(k, "_", "-"), describe(m.Supports[k])})
			}
			fmt.Fprintln(a.Out)
			a.printer.Table([]string{"FLAG", "VALUES"}, table)
			return nil
		},
	}

	refresh := &cobra.Command{
		Use:   "refresh [provider]",
		Short: "Forget cached model lists and parameters",
		Args:  cobra.MaximumNArgs(1),
	}
	refresh.RunE = func(_ *cobra.Command, args []string) error {
		set, err := a.providers()
		if err != nil {
			return err
		}
		names := set.Names()
		if len(args) == 1 {
			names = args
		}
		for _, n := range names {
			if d, err := config.CacheDir(n); err == nil {
				if err := os.RemoveAll(d); err != nil {
					return err
				}
			}
		}
		return nil
	}

	cmd.AddCommand(list, show, refresh)
	return cmd
}

func describe(v any) string {
	switch x := v.(type) {
	case bool:
		if x {
			return "any"
		}
		return "no"
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = tmpl.Text(e)
		}
		return strings.Join(parts, ", ")
	case string:
		if strings.Contains(x, "..") {
			return strings.Replace(x, "..", " to ", 1)
		}
		return x
	}
	return "up to " + tmpl.Text(v) + " files"
}

func (a *App) newTaskCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "task", Short: "Check, wait for, and list tasks"}

	var getOut string
	get := &cobra.Command{
		Use:   "get <task>",
		Short: "Show a task, checking the provider when it is unfinished",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, e, err := a.loadTask(args[0])
			if err != nil {
				return err
			}
			if !t.Done() {
				if t, err = e.Poll(cmd.Context(), t); err != nil {
					return err
				}
			}
			return a.finish(cmd.Context(), e, t, &waitOpts{noWait: true, out: getOut})
		},
	}
	get.Flags().StringVarP(&getOut, "out", "o", "", "save results into this directory or file")

	var w waitOpts
	wait := &cobra.Command{
		Use:   "wait <task>",
		Short: "Wait for a task to finish",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, e, err := a.loadTask(args[0])
			if err != nil {
				return err
			}
			return a.finish(cmd.Context(), e, t, &w)
		},
	}
	w.register(wait.Flags(), false)

	var limit int
	list := &cobra.Command{
		Use:   "list",
		Short: "List recent tasks",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			tasks, err := config.ListTasks()
			if err != nil {
				return err
			}
			if limit > 0 && len(tasks) > limit {
				tasks = tasks[:limit]
			}
			if a.printer.IsJSON() {
				if tasks == nil {
					tasks = []*gen.Task{}
				}
				return a.printer.JSON(tasks)
			}
			var table [][]string
			for _, t := range tasks {
				table = append(table, []string{t.ID, t.Created.Local().Format("2006-01-02 15:04"), t.Provider + ":" + t.Model, t.Status})
			}
			a.printer.Table([]string{"TASK", "CREATED", "MODEL", "STATUS"}, table)
			return nil
		},
	}
	list.Flags().IntVar(&limit, "limit", 20, "how many tasks to show (0 for all)")

	cmd.AddCommand(get, wait, list)
	return cmd
}

func (a *App) loadTask(id string) (*gen.Task, *engine.Engine, error) {
	t, err := config.LoadTask(id)
	if err != nil {
		return nil, nil, err
	}
	e, err := a.engine(t.Provider, true)
	if err != nil {
		return nil, nil, err
	}
	if t.Host != a.cfg.Hosts[t.Provider] {
		if u, err := e.Provider.HostURL(t.Host); err == nil {
			e.Client.BaseURL = u
		}
	}
	return t, e, nil
}

func (a *App) newBalanceCmd() *cobra.Command {
	var provName string
	cmd := &cobra.Command{
		Use:   "balance",
		Short: "Show account balances",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			set, err := a.providers()
			if err != nil {
				return err
			}
			names := set.Names()
			if provName != "" {
				names = []string{provName}
			}
			type row struct {
				Provider string `json:"provider"`
				Amount   string `json:"amount,omitempty"`
				Currency string `json:"currency,omitempty"`
				Error    string `json:"error,omitempty"`
			}
			var rows []row
			for _, n := range names {
				r := row{Provider: n}
				e, err := a.engine(n, true)
				if err == nil {
					r.Amount, r.Currency, err = e.Balance(cmd.Context())
				}
				switch {
				case errors.Is(err, errors.ErrUnsupported):
					r.Error = "the provider file has no [balance]"
				case err != nil:
					if provName != "" {
						return err
					}
					r.Error = err.Error()
				}
				rows = append(rows, r)
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(rows)
			}
			var table [][]string
			for _, r := range rows {
				table = append(table, []string{r.Provider, money(r.Amount), r.Currency, r.Error})
			}
			a.printer.Table([]string{"PROVIDER", "BALANCE", "CURRENCY", ""}, table)
			return nil
		},
	}
	cmd.Flags().StringVar(&provName, "provider", "", "only this provider")
	return cmd
}
