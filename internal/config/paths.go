package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// EnvLookup returns the value of an environment variable, or the empty
// string when the variable is unset. It exists so tests can drive path
// resolution with an injected table (a temporary HOME) instead of the real
// process environment (docs/ARRANQUE.md §14, CORE-02).
type EnvLookup func(key string) string

// OSEnv is the default EnvLookup, backed by the process environment.
func OSEnv(key string) string { return os.Getenv(key) }

// Paths holds the storage locations of tramites-cli (docs/ARRANQUE.md §7):
//
//	config: $XDG_CONFIG_HOME/tramites-cli/config.toml
//	data:   $XDG_DATA_HOME/tramites-cli/
type Paths struct {
	// ConfigPath is the path of the TOML configuration file.
	ConfigPath string
	// DataDir is the directory that holds snapshots and watch state.
	DataDir string
}

// ResolvePaths resolves the storage locations honouring the XDG base
// directory variables. Relative XDG values are ignored, as the XDG
// specification demands.
//
// Fallbacks when a variable is unset or relative:
//
//   - On Windows, %AppData% for config and data, the same location
//     os.UserConfigDir resolves to; XDG-style dot directories under the
//     home directory are never invented there.
//   - Otherwise $HOME with the conventional suffixes .config and
//     .local/share.
//
// ResolvePaths never touches the filesystem; use EnsureDirs to create
// the directories. Nothing is resolved at package import time: the paths
// exist only when a caller asks for them.
func ResolvePaths(lookup EnvLookup) (Paths, error) {
	if lookup == nil {
		lookup = OSEnv
	}

	var (
		configBase, dataBase string
		err                  error
	)
	if runtime.GOOS == "windows" {
		if configBase, err = windowsBase(lookup, "XDG_CONFIG_HOME", "AppData"); err != nil {
			return Paths{}, err
		}
		if dataBase, err = windowsBase(lookup, "XDG_DATA_HOME", "AppData"); err != nil {
			return Paths{}, err
		}
	} else {
		if configBase, err = unixBase(lookup, "XDG_CONFIG_HOME", ".config"); err != nil {
			return Paths{}, err
		}
		if dataBase, err = unixBase(lookup, "XDG_DATA_HOME", filepath.Join(".local", "share")); err != nil {
			return Paths{}, err
		}
	}

	return Paths{
		ConfigPath: filepath.Join(configBase, "tramites-cli", "config.toml"),
		DataDir:    filepath.Join(dataBase, "tramites-cli"),
	}, nil
}

// unixBase resolves one base directory on Unix-like systems: the XDG
// variable when it holds an absolute path, otherwise the home directory
// plus suffix.
func unixBase(lookup EnvLookup, xdgVar, suffix string) (string, error) {
	if base := absolute(lookup(xdgVar)); base != "" {
		return base, nil
	}
	home := lookup("HOME")
	if home == "" {
		return "", fmt.Errorf("config: cannot determine the base directory: %s is unset and HOME is not set", xdgVar)
	}
	return filepath.Join(home, suffix), nil
}

// windowsBase resolves one base directory on Windows: the XDG variable
// when it holds an absolute path, otherwise the given well-known variable
// (%AppData%), which is where os.UserConfigDir points.
func windowsBase(lookup EnvLookup, xdgVar, shellVar string) (string, error) {
	if base := absolute(lookup(xdgVar)); base != "" {
		return base, nil
	}
	base := lookup(shellVar)
	if base == "" {
		return "", fmt.Errorf("config: cannot determine the base directory: %s is unset and %%%s%% is not set", xdgVar, shellVar)
	}
	return base, nil
}

// absolute returns dir only when it is a non-empty absolute path; relative
// XDG values are ignored per the XDG base directory specification.
func absolute(dir string) string {
	if dir == "" || !filepath.IsAbs(dir) {
		return ""
	}
	return dir
}

// EnsureDirs creates the directory behind every path (config, data) with
// permission 0700: they hold personal locations (docs/ARRANQUE.md §7).
// It is idempotent and does nothing when a directory already exists, so
// it never widens the permission of a directory the user tightened by
// hand.
func (p Paths) EnsureDirs() error {
	dirs := []string{filepath.Dir(p.ConfigPath), p.DataDir}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("config: cannot create directory %s: %w", dir, err)
		}
	}
	return nil
}
