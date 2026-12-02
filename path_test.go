package configreader

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePath(t *testing.T) {
	tests := []struct {
		name         string
		create       []string
		appName      string
		explicitPath string
		wantPath     string
		wantErr      error
	}{
		{
			name:     "root-level file",
			create:   []string{"sample.toml"},
			appName:  "sample",
			wantPath: "sample.toml",
		},
		{
			name:     "dot config file",
			create:   []string{filepath.Join(".config", "sample.toml")},
			appName:  "sample",
			wantPath: filepath.Join(".config", "sample.toml"),
		},
		{
			name:         "explicit path overrides defaults",
			create:       []string{"sample.toml", filepath.Join(".config", "sample.toml")},
			explicitPath: "custom/location.toml",
			wantPath:     "custom/location.toml",
		},
		{
			name:    "missing files",
			appName: "sample",
			wantErr: ErrNoConfigFile,
		},
		{
			name:    "both defaults exist",
			create:  []string{"sample.toml", filepath.Join(".config", "sample.toml")},
			appName: "sample",
			wantErr: ErrMultipleConfigFiles,
		},
		{
			name:    "reject path separators in app name",
			appName: "../sample",
			wantErr: ErrInvalidAppName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalWorkingDirectory, err := os.Getwd()
			if err != nil {
				t.Fatalf("get working directory: %v", err)
			}

			dir := t.TempDir()
			if err := os.Chdir(dir); err != nil {
				t.Fatalf("change working directory: %v", err)
			}
			t.Cleanup(func() {
				if err := os.Chdir(originalWorkingDirectory); err != nil {
					t.Errorf("restore working directory: %v", err)
				}
			})

			for _, relativePath := range tt.create {
				fullPath := filepath.Join(dir, relativePath)
				if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
					t.Fatalf("create config directory: %v", err)
				}
				if err := os.WriteFile(fullPath, []byte("name = \"test\"\n"), 0o600); err != nil {
					t.Fatalf("create config file: %v", err)
				}
			}

			gotPath, gotErr := ResolvePath(tt.appName, tt.explicitPath)
			if tt.wantErr != nil {
				if !errors.Is(gotErr, tt.wantErr) {
					t.Fatalf("ResolvePath() error = %v, want errors.Is(_, %v)", gotErr, tt.wantErr)
				}
				return
			}
			if gotErr != nil {
				t.Fatalf("ResolvePath() error = %v", gotErr)
			}
			if gotPath != tt.wantPath {
				t.Fatalf("ResolvePath() = %q, want %q", gotPath, tt.wantPath)
			}
		})
	}
}
