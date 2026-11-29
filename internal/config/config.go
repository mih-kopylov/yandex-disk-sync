package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds the application parameters, each overridable in order of
// priority: command-line flag > environment variable > config file.
type Config struct {
	ClientID       string `yaml:"client_id" help:"Yandex OAuth client ID." env:"YDS_CLIENT_ID"`
	ClientSecret   string `yaml:"client_secret" help:"Yandex OAuth client secret." env:"YDS_CLIENT_SECRET"`
	Token          string `yaml:"token" kong:"-"`
	RefreshToken   string `yaml:"refresh_token" kong:"-"`
	TokenExpiresAt int64  `yaml:"token_expires_at" kong:"-"`
	Local          string `yaml:"local" help:"Local directory to synchronize." env:"YDS_LOCAL"`
	Remote         string `yaml:"remote" help:"Remote path on Yandex Disk. Defaults to a folder with the local dir name." env:"YDS_REMOTE"`

	path string
}

// Load completes the config initialization: for every parameter left empty
// (no flag/env value) it takes the value from the config file, then validates
// that all parameters are set. An empty path selects the default location,
// ~/.config/yandex-disk-sync.yaml.
func (c *Config) Load(path string) error {
	if err := c.merge(path); err != nil {
		return err
	}
	return c.validate()
}

// LoadAuth initializes the config for the login command: it merges flag/env/file
// and validates that the OAuth client credentials are present.
func (c *Config) LoadAuth(path string) error {
	if err := c.merge(path); err != nil {
		return err
	}
	if c.ClientID == "" || c.ClientSecret == "" {
		return fmt.Errorf("required parameters are missing: client_id (--client-id, $YDS_CLIENT_ID, or config client_id), client_secret (--client-secret, $YDS_CLIENT_SECRET, or config client_secret)")
	}
	return nil
}

// Save writes the config back to the file it was loaded from.
func (c *Config) Save() error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0o600)
}

// LocalPath returns the local directory with a leading ~ expanded to the home
// directory.
func (c *Config) LocalPath() string {
	if c.Local == "~" || strings.HasPrefix(c.Local, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, c.Local[1:])
		}
	}
	return c.Local
}

func (c *Config) merge(path string) error {
	fileCfg, err := readFile(path)
	if err != nil {
		return err
	}
	c.path = fileCfg.path
	c.ClientID = firstNonEmpty(c.ClientID, fileCfg.ClientID)
	c.ClientSecret = firstNonEmpty(c.ClientSecret, fileCfg.ClientSecret)
	c.Token = firstNonEmpty(c.Token, fileCfg.Token)
	c.RefreshToken = firstNonEmpty(c.RefreshToken, fileCfg.RefreshToken)
	if c.TokenExpiresAt == 0 {
		c.TokenExpiresAt = fileCfg.TokenExpiresAt
	}
	c.Local = firstNonEmpty(c.Local, fileCfg.Local)
	c.Remote = firstNonEmpty(c.Remote, fileCfg.Remote)
	return nil
}

func readFile(path string) (*Config, error) {
	if path == "" {
		path = defaultPath()
	}
	cfg := &Config{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if err := writeTemplate(path); err != nil {
				return nil, err
			}
			return cfg, nil
		}
		return nil, err
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	return cfg, nil
}

// writeTemplate creates a default, editable config file at the given path.
func writeTemplate(path string) error {
	tmpl := `# yandex-disk-sync configuration
# Edit the values below, or run 'login' to obtain an access token.

client_id: ""
client_secret: ""
token: ""
refresh_token: ""
token_expires_at: 0
local: ""
remote: ""
`
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(tmpl), 0o600)
}

func (c *Config) validate() error {
	var missing []string
	if c.Token == "" {
		missing = append(missing, "token (run 'login' or set token in config)")
	}
	if c.Local == "" {
		missing = append(missing, "local (--local, $YDS_LOCAL, or config local)")
	}
	if c.Remote == "" {
		missing = append(missing, "remote (--remote, $YDS_REMOTE, or config remote)")
	}
	if len(missing) > 0 {
		return fmt.Errorf("required parameters are missing: %s", strings.Join(missing, ", "))
	}
	return nil
}

func defaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "yandex-disk-sync.yaml"
	}
	return filepath.Join(home, ".config", "yandex-disk-sync.yaml")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
