package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFillsFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.yaml")
	os.WriteFile(path, []byte("token: tok\nlocal: /l\nremote: /r\n"), 0o600)

	cfg := &Config{}
	if err := cfg.Load(path); err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Token != "tok" || cfg.Local != "/l" || cfg.Remote != "/r" {
		t.Errorf("got %+v", cfg)
	}
}

func TestLoadFlagOverridesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.yaml")
	os.WriteFile(path, []byte("token: tok\nlocal: /file-local\nremote: /file-remote\n"), 0o600)

	cfg := &Config{Local: "/flag-local", Remote: "/flag-remote"}
	if err := cfg.Load(path); err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Local != "/flag-local" || cfg.Remote != "/flag-remote" {
		t.Errorf("got %+v", cfg)
	}
}

func TestLoadMissingParams(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.yaml")
	os.WriteFile(path, []byte("local: /x\n"), 0o600)

	cfg := &Config{}
	err := cfg.Load(path)
	if err == nil {
		t.Fatal("expected error for missing params")
	}
	if !strings.Contains(err.Error(), "token") || !strings.Contains(err.Error(), "remote") {
		t.Errorf("error should mention missing token and remote, got: %v", err)
	}
}

func TestSaveAndReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.yaml")

	cfg := &Config{
		ClientID:       "cid",
		ClientSecret:   "secret",
		Token:          "access",
		RefreshToken:   "refresh",
		TokenExpiresAt: 12345,
		Local:          "/l",
		Remote:         "/r",
	}
	cfg.path = path
	if err := cfg.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	reloaded := &Config{}
	if err := reloaded.Load(path); err != nil {
		t.Fatalf("load: %v", err)
	}
	if reloaded.ClientID != "cid" || reloaded.Token != "access" || reloaded.RefreshToken != "refresh" ||
		reloaded.TokenExpiresAt != 12345 || reloaded.Local != "/l" || reloaded.Remote != "/r" {
		t.Errorf("reloaded mismatch: %+v", reloaded)
	}
}

func TestLoadAuthMissingCreds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.yaml")
	os.WriteFile(path, []byte("token: x\n"), 0o600)

	cfg := &Config{}
	err := cfg.LoadAuth(path)
	if err == nil {
		t.Fatal("expected error for missing client credentials")
	}
	if !strings.Contains(err.Error(), "client_id") {
		t.Errorf("error should mention client_id, got: %v", err)
	}
}

func TestLoadCreatesTemplate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "config.yaml")

	cfg := &Config{}
	if err := cfg.Load(path); err == nil {
		t.Fatal("expected validation error for empty template")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("template not created: %v", err)
	}
	if !strings.Contains(string(data), "client_id:") || !strings.Contains(string(data), "local:") {
		t.Errorf("template missing expected keys:\n%s", data)
	}
}

func TestFirstNonEmpty(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{[]string{"", "b", "c"}, "b"},
		{[]string{"a", "", "c"}, "a"},
		{[]string{"", "", ""}, ""},
	}
	for _, c := range cases {
		if got := firstNonEmpty(c.in...); got != c.want {
			t.Errorf("firstNonEmpty(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestLocalPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("home: %v", err)
	}

	cases := []struct {
		local string
		want  string
	}{
		{"~/docs", filepath.Join(home, "docs")},
		{"~", home},
		{"/abs/path", "/abs/path"},
		{"relative/path", "relative/path"},
	}
	for _, c := range cases {
		cfg := &Config{Local: c.local}
		if got := cfg.LocalPath(); got != c.want {
			t.Errorf("LocalPath() = %q, want %q", got, c.want)
		}
	}
}
