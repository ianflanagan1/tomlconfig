package configreader

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrNoConfigFile indicates that neither default config file was found.
	ErrNoConfigFile = errors.New("no config file found")

	// ErrMultipleConfigFiles indicates that both default config files exist.
	ErrMultipleConfigFiles = errors.New("multiple config files found")

	// ErrInvalidAppName indicates that appName cannot safely be used as a
	// filename component for default config discovery.
	ErrInvalidAppName = errors.New("invalid application name")
)

// ResolvePath chooses the config file to use.
//
// When explicitPath is non-empty, it is returned unchanged. It takes
// precedence over default discovery; existence and readability are checked
// later by Load.
//
// Otherwise, ResolvePath searches relative to the process's current working
// directory, in these locations:
//
//   - ./{appName}.toml
//   - ./.config/{appName}.toml
//
// It returns the sole file found. It returns ErrNoConfigFile if neither exists
// and ErrMultipleConfigFiles if both exist. Existing candidates must be
// regular files (symbolic links to regular files are accepted).
func ResolvePath(appName string, explicitPath string) (string, error) {
	if explicitPath != "" {
		return explicitPath, nil
	}

	if appName == "" || appName == "." || appName == ".." ||
		strings.ContainsAny(appName, `/\`) || filepath.VolumeName(appName) != "" ||
		strings.EqualFold(filepath.Ext(appName), ".toml") {
		return "", fmt.Errorf("%w: %q must be a single filename component without an extension", ErrInvalidAppName, appName)
	}

	candidates := []string{
		appName + ".toml",
		filepath.Join(".config", appName+".toml"),
	}

	existing := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return "", fmt.Errorf("check config file %q: %w", candidate, err)
		}

		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("config path %q is not a regular file", candidate)
		}

		existing = append(existing, candidate)
	}

	switch len(existing) {
	case 0:
		return "", fmt.Errorf("%w for application %q (checked %q and %q)", ErrNoConfigFile, appName, candidates[0], candidates[1])
	case 1:
		return existing[0], nil
	default:
		return "", fmt.Errorf("%w for application %q: %q and %q", ErrMultipleConfigFiles, appName, existing[0], existing[1])
	}
}
