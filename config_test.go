package configreader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testConfig struct {
	Name    string `toml:"name"`
	Enabled bool   `toml:"enabled"`
}

func TestLoad(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "app.toml")
	contents := "name = \"example\"\nenabled = true\n"
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	got, err := Load[testConfig](path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Name != "example" || !got.Enabled {
		t.Fatalf("Load() = %+v, want Name=example and Enabled=true", got)
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "app.toml")
	if err := os.WriteFile(path, []byte("name = \"example\"\nenabeld = true\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	_, err := Load[testConfig](path)
	if err == nil {
		t.Fatal("Load() error = nil, want unknown-field error")
	}
	if !strings.Contains(err.Error(), "enabeld") {
		t.Fatalf("Load() error = %q, want it to mention the unknown key", err)
	}
}

func TestLoadReturnsErrorForMissingFile(t *testing.T) {
	t.Parallel()

	_, err := Load[testConfig](filepath.Join(t.TempDir(), "missing.toml"))
	if err == nil {
		t.Fatal("Load() error = nil, want an error")
	}
}
