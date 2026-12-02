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
	name, err := data.String("name")
	if err != nil {
		return testConfig{}, err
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

type testServer struct {
	Host string
}

func parseTestServer(data configreader.Data) (testServer, error) {
	server, err := data.Table("server")
	if err != nil {
		return testServer{}, err
	}
	host, err := server.String("host")
	if err != nil {
		return testServer{}, err
	}
	return testServer{Host: host}, nil
}

func TestUnknownKeys(t *testing.T) {
	tests := []struct {
		name      string
		contents  string
		wantInErr string
	}{
		{
			name:      "a top-level key the parser never reads is rejected",
			contents:  "stale = 1\n[server]\nhost = \"localhost\"\n",
			wantInErr: "stale: unknown key",
		},
		{
			name:      "a key inside a table is named by its full path",
			contents:  "[server]\nhost = \"localhost\"\nprot = 8080\n",
			wantInErr: "server.prot: unknown key",
		},
		{
			name:      "a table the parser never reads is rejected as a whole",
			contents:  "[server]\nhost = \"localhost\"\n[legacy]\nmode = \"old\"\n",
			wantInErr: "legacy: unknown key",
		},
		{
			name:      "every unknown key is named, in order",
			contents:  "zeta = 1\nalpha = 2\n[server]\nhost = \"localhost\"\n",
			wantInErr: "alpha, zeta: unknown key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := inTempDir(t, nil)
			path := filepath.Join(dir, "app.toml")
			writeConfig(t, path, tt.contents)

			_, err := configreader.Load("app", &path, parseTestServer)
			if !errors.Is(err, configreader.ErrUnknownKey) {
				t.Fatalf("Load() error = %v, want errors.Is(_, ErrUnknownKey)", err)
			}
			if !strings.Contains(err.Error(), tt.wantInErr) {
				t.Fatalf("Load() error = %q, want it to contain %q", err, tt.wantInErr)
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("Load() error = %q, want it to name %q", err, path)
			}
		})
	}
}

func TestAFileWhoseEveryKeyIsReadIsAccepted(t *testing.T) {
	dir := inTempDir(t, nil)
	path := filepath.Join(dir, "app.toml")
	writeConfig(t, path, "[server]\nhost = \"localhost\"\n")

	got, err := configreader.Load("app", &path, parseTestServer)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Host != "localhost" {
		t.Fatalf("Load() host = %q, want %q", got.Host, "localhost")
	}
}

func parseTestServers(data configreader.Data) ([]testServer, error) {
	tables, err := data.Tables("servers")
	if err != nil {
		return nil, err
	}
	servers := make([]testServer, 0, len(tables))
	for _, table := range tables {
		host, err := table.String("host")
		if err != nil {
			return nil, err
		}
		servers = append(servers, testServer{Host: host})
	}
	return servers, nil
}

func TestAnUnknownKeyInAnArrayOfTablesIsNamedByItsIndex(t *testing.T) {
	dir := inTempDir(t, nil)
	path := filepath.Join(dir, "app.toml")
	writeConfig(t, path, "[[servers]]\nhost = \"a\"\n[[servers]]\nhost = \"b\"\nprot = 1\n")

	_, err := configreader.Load("app", &path, parseTestServers)
	if !errors.Is(err, configreader.ErrUnknownKey) {
		t.Fatalf("Load() error = %v, want errors.Is(_, ErrUnknownKey)", err)
	}
	if !strings.Contains(err.Error(), "servers[1].prot: unknown key") {
		t.Fatalf("Load() error = %q, want it to name servers[1].prot", err)
	}
}

func TestAnArrayOfTablesWhoseEveryKeyIsReadIsAccepted(t *testing.T) {
	dir := inTempDir(t, nil)
	path := filepath.Join(dir, "app.toml")
	writeConfig(t, path, "[[servers]]\nhost = \"a\"\n[[servers]]\nhost = \"b\"\n")

	got, err := configreader.Load("app", &path, parseTestServers)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got) != 2 || got[0].Host != "a" || got[1].Host != "b" {
		t.Fatalf("Load() = %+v, want hosts a and b", got)
	}
}
