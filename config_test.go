package configreader_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	configreader "github.com/ianflanagan1/config-reader"
)

type testConfig struct {
	Name string
}

func parseTestConfig(data configreader.Data) (testConfig, error) {
	name, ok := data["name"].(string)
	if !ok {
		return testConfig{}, errors.New("name must be a string")
	}
	return testConfig{Name: name}, nil
}

// inTempDir makes a fresh temporary directory the working directory for the
// rest of the test, writes each file in files with the given name value, and
// restores the original working directory afterwards.
func inTempDir(t *testing.T, files map[string]string) string {
	t.Helper()

	original, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("change working directory: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	for relativePath, name := range files {
		writeConfig(t, filepath.Join(dir, relativePath), "name = \""+name+"\"\n")
	}
	return dir
}

func writeConfig(t *testing.T, path string, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func TestWithoutAPathTheRootLevelDefaultFileIsLoaded(t *testing.T) {
	inTempDir(t, map[string]string{"app.toml": "root"})

	got, err := configreader.Load("app", nil, parseTestConfig)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Name != "root" {
		t.Fatalf("Load() name = %q, want %q", got.Name, "root")
	}
}

func TestWithoutAPathTheDotConfigDefaultFileIsLoaded(t *testing.T) {
	inTempDir(t, map[string]string{filepath.Join(".config", "app.toml"): "dot-config"})

	got, err := configreader.Load("app", nil, parseTestConfig)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Name != "dot-config" {
		t.Fatalf("Load() name = %q, want %q", got.Name, "dot-config")
	}
}

func TestAGivenPathIsLoadedInsteadOfTheDefaultFiles(t *testing.T) {
	dir := inTempDir(t, map[string]string{
		"app.toml":                           "root",
		filepath.Join(".config", "app.toml"): "dot-config",
	})
	path := filepath.Join(dir, "custom", "location.toml")
	writeConfig(t, path, "name = \"custom\"\n")

	got, err := configreader.Load("app", &path, parseTestConfig)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Name != "custom" {
		t.Fatalf("Load() name = %q, want %q", got.Name, "custom")
	}
}

func TestAGivenEmptyPathIsAnErrorRatherThanARequestForTheDefaults(t *testing.T) {
	inTempDir(t, map[string]string{"app.toml": "root"})
	path := ""

	_, err := configreader.Load("app", &path, parseTestConfig)
	if err == nil {
		t.Fatal("Load() error = nil, want an error for an empty path")
	}
}

func TestAGivenPathThatDoesNotExistIsAnErrorRatherThanFallingBackToTheDefaults(t *testing.T) {
	dir := inTempDir(t, map[string]string{"app.toml": "root"})
	path := filepath.Join(dir, "missing.toml")

	_, err := configreader.Load("app", &path, parseTestConfig)
	if err == nil {
		t.Fatal("Load() error = nil, want an error for a missing file")
	}
}

func TestDefaultDiscoveryFailures(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		appName string
		wantErr error
	}{
		{
			name:    "neither default file existing is ErrNoConfigFile",
			appName: "app",
			wantErr: configreader.ErrNoConfigFile,
		},
		{
			name: "both default files existing is ErrMultipleConfigFiles",
			files: map[string]string{
				"app.toml":                           "root",
				filepath.Join(".config", "app.toml"): "dot-config",
			},
			appName: "app",
			wantErr: configreader.ErrMultipleConfigFiles,
		},
		{
			name:    "an app name with a path separator is ErrInvalidAppName",
			appName: "../app",
			wantErr: configreader.ErrInvalidAppName,
		},
		{
			name:    "an app name with a .toml extension is ErrInvalidAppName",
			appName: "app.toml",
			wantErr: configreader.ErrInvalidAppName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inTempDir(t, tt.files)

			_, err := configreader.Load(tt.appName, nil, parseTestConfig)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Load() error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
		})
	}
}

func TestAParseFailureIsReturnedWithTheFilePath(t *testing.T) {
	dir := inTempDir(t, nil)
	path := filepath.Join(dir, "app.toml")
	writeConfig(t, path, "name = 42\n")

	_, err := configreader.Load("app", &path, parseTestConfig)
	if err == nil {
		t.Fatal("Load() error = nil, want a parse error")
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("Load() error = %q, want it to name %q", err, path)
	}
}
