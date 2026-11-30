package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/pelletier/go-toml/v2"
)

// Load reads the TOML configuration at path.
//
// A missing file is not an error: the defaults are returned so the tool
// works out of the box. A file whose permissions are wider than 0600 is a
// loud usage error: the config holds personal locations that must never
// be group or world readable (docs/ARRANQUE.md §7); the check does not
// apply on Windows, where POSIX permission bits do not exist and access
// is governed by ACLs.
//
// A user-fixable defect in the file — a typo, an unknown key, an invalid
// day — is a usage error (exit 2) built with internal/errs, never a
// silent default and never a panic. Unknown keys are rejected because a
// silently ignored typo is a config bug the user cannot see.
func Load(path string) (*Config, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return nil, errs.Internal(
			fmt.Sprintf("config: cannot read %s: %v", path, err),
			fmt.Sprintf("Check that %s is accessible again, or run the command once more.", path))
	}
	if info.IsDir() {
		return nil, errs.Usage(
			fmt.Sprintf("config: %s is a directory, want a TOML file", path),
			fmt.Sprintf("Remove the directory from %s, or move the config file elsewhere.", path))
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, errs.Usage(
			fmt.Sprintf("config: %s has permissions %04o, want 0600", path, info.Mode().Perm()),
			fmt.Sprintf("The config holds personal locations and must not be group or world readable (run: chmod 600 %s).", path))
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errs.Internal(
			fmt.Sprintf("config: cannot read %s: %v", path, err),
			fmt.Sprintf("Check that %s is readable again, or run the command once more.", path))
	}

	cfg, err := decode(data)
	if err != nil {
		return nil, asUsage(err)
	}
	if cfg.Calendars == nil {
		cfg.Calendars = map[string]CalendarDays{}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// decode parses strict TOML (unknown keys fail) into the configuration.
func decode(data []byte) (*Config, error) {
	var cfg Config
	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// asUsage wraps a decode failure as a usage error, keeping the TOML
// detail: a malformed file is always the user's to fix.
func asUsage(err error) error {
	// A typed error already says what is wrong and carries its own hint:
	// wrapping it again produces "usage: ... toml: usage: ..." for the user.
	var typed errs.Error
	if errors.As(err, &typed) {
		return typed
	}
	return errs.Usage(
		fmt.Sprintf("config: the config file is not valid: %v", err),
		"Fix the config file and try again.")
}
