// Package config holds the CLI's settings, installed provider files,
// credentials, and task records.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zalando/go-keyring"

	"github.com/djyde/vibetoken-cli/internal/gen"
)

// EnvConfigDir overrides the configuration directory.
const EnvConfigDir = "IMGPLUG_CONFIG_DIR"

// App is the program name, used for directories and the keychain entry.
const App = "imgplug"

// Config is config.json. Every field is optional.
type Config struct {
	DefaultProvider string `json:"default_provider,omitempty"`
	// Hosts picks a provider's alternative host by name.
	Hosts map[string]string `json:"hosts,omitempty"`
	// Keys holds API keys when no system keychain is available.
	Keys map[string]string `json:"keys,omitempty"`
}

// Dir is the configuration directory.
func Dir() (string, error) {
	if d := os.Getenv(EnvConfigDir); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, App), nil
}

func sub(name string) (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, name), nil
}

// ProvidersDir holds installed provider files.
func ProvidersDir() (string, error) { return sub("providers") }

// TasksDir holds one JSON record per task.
func TasksDir() (string, error) { return sub("tasks") }

// CacheDir holds a provider's catalog cache.
func CacheDir(provider string) (string, error) {
	if os.Getenv(EnvConfigDir) != "" {
		return sub(filepath.Join("cache", provider))
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, App, provider), nil
}

// Path is the config file.
func Path() (string, error) { return sub("config.json") }

// Load reads the config file. A missing file is an empty config.
func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	return &c, nil
}

// Save writes the config file, readable only by the owner since it may hold keys.
func (c *Config) Save() error {
	p, err := Path()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(p, append(b, '\n'))
}

func writeFile(p string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// Key sources.
const (
	SourceFlag    = "flag"
	SourceEnv     = "env"
	SourceKeyring = "keyring"
	SourceFile    = "file"
)

// KeyEnv is the environment variable for a provider's key, such as
// IMGPLUG_MY_PROVIDER_KEY.
func KeyEnv(provider string) string {
	return "IMGPLUG_" + strings.ToUpper(strings.ReplaceAll(provider, "-", "_")) + "_KEY"
}

// Key finds a provider's API key: $IMGPLUG_<NAME>_KEY, then extraEnv (the
// provider file's auth.env), then the keychain, then the config file.
func (c *Config) Key(provider, extraEnv string) (key, source string) {
	if k := os.Getenv(KeyEnv(provider)); k != "" {
		return k, SourceEnv
	}
	if extraEnv != "" {
		if k := os.Getenv(extraEnv); k != "" {
			return k, SourceEnv
		}
	}
	if k, err := keyring.Get(App, provider); err == nil && k != "" {
		return k, SourceKeyring
	}
	if k := c.Keys[provider]; k != "" {
		return k, SourceFile
	}
	return "", ""
}

// SaveKey stores a key in the keychain, or in the config file when
// toFile is set or no keychain works. It returns where the key went.
func (c *Config) SaveKey(provider, key string, toFile bool) (string, error) {
	if !toFile {
		if err := keyring.Set(App, provider, key); err == nil {
			if _, ok := c.Keys[provider]; ok {
				delete(c.Keys, provider)
				if err := c.Save(); err != nil {
					return "", err
				}
			}
			return SourceKeyring, nil
		}
	}
	if c.Keys == nil {
		c.Keys = map[string]string{}
	}
	c.Keys[provider] = key
	if err := c.Save(); err != nil {
		return "", err
	}
	_ = keyring.Delete(App, provider)
	return SourceFile, nil
}

// DeleteKey removes a provider's stored key from both stores.
func (c *Config) DeleteKey(provider string) error {
	if err := keyring.Delete(App, provider); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	if _, ok := c.Keys[provider]; ok {
		delete(c.Keys, provider)
		return c.Save()
	}
	return nil
}

// NewTaskID returns a new local task id.
func NewTaskID() string { return strings.ReplaceAll(uuid.NewString(), "-", "")[:12] }

// SaveTask writes a task record.
func SaveTask(t *gen.Task) error {
	d, err := TasksDir()
	if err != nil {
		return err
	}
	t.Updated = time.Now().UTC()
	b, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(d, t.ID+".json"), append(b, '\n'))
}

// LoadTask reads a task record by local id.
func LoadTask(id string) (*gen.Task, error) {
	d, err := TasksDir()
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(id, `/\.`) {
		return nil, gen.Usagef("invalid task id %q", id)
	}
	b, err := os.ReadFile(filepath.Join(d, id+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, gen.Usagef("no task %q; see `%s task list`", id, App)
	}
	if err != nil {
		return nil, err
	}
	var t gen.Task
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, fmt.Errorf("task %s: %w", id, err)
	}
	return &t, nil
}

// ListTasks returns task records, newest first.
func ListTasks() ([]*gen.Task, error) {
	d, err := TasksDir()
	if err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(d, "*.json"))
	if err != nil {
		return nil, err
	}
	var tasks []*gen.Task
	for _, f := range files {
		t, err := LoadTask(strings.TrimSuffix(filepath.Base(f), ".json"))
		if err == nil {
			tasks = append(tasks, t)
		}
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].Created.After(tasks[j].Created) })
	return tasks, nil
}
