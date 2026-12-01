package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testLookup(env map[string]string) EnvLookup {
	return func(key string) string { return env[key] }
}

// baseEnv provides the fallback variables of every platform so the cases
// below only need to set the XDG variable under test: HOME is the POSIX
// fallback and AppData/LocalAppData the Windows one. Carrying both keeps
// the table platform-agnostic instead of silently depending on the host.
func baseEnv() map[string]string {
	return map[string]string{
		"HOME":         "/home/test",
		"AppData":      `C:\AppData`,
		"LocalAppData": `C:\LocalAppData`,
	}
}

// wrapBase merges extra environment entries over baseEnv.
func wrapBase(extra map[string]string) map[string]string {
	env := baseEnv()
	for k, v := range extra {
		env[k] = v
	}
	return env
}

func TestResolvePathsHonoursXDGVariables(t *testing.T) {
	configBase := filepath.Join(t.TempDir(), "config")
	dataBase := filepath.Join(t.TempDir(), "data")
	tests := []struct {
		name string
		env  map[string]string
		want Paths
	}{
		{
			name: "config",
			env:  wrapBase(map[string]string{"XDG_CONFIG_HOME": configBase}),
			want: Paths{ConfigPath: filepath.Join(configBase, "tramites-cli", "config.toml")},
		},
		{
			name: "data",
			env:  wrapBase(map[string]string{"XDG_DATA_HOME": dataBase}),
			want: Paths{DataDir: filepath.Join(dataBase, "tramites-cli")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolvePaths(testLookup(tt.env))
			if err != nil {
				t.Fatalf("ResolvePaths() error = %v", err)
			}
			if tt.want.ConfigPath != "" && got.ConfigPath != tt.want.ConfigPath {
				t.Errorf("ConfigPath = %q, want %q", got.ConfigPath, tt.want.ConfigPath)
			}
			if tt.want.DataDir != "" && got.DataDir != tt.want.DataDir {
				t.Errorf("DataDir = %q, want %q", got.DataDir, tt.want.DataDir)
			}
		})
	}
}

func TestResolvePathsIgnoresRelativeXDGValues(t *testing.T) {
	// The XDG base directory specification says relative values must be ignored.
	home := t.TempDir()
	env := baseEnv()
	env["HOME"] = home
	env["XDG_CONFIG_HOME"] = "relative/path"
	env["XDG_DATA_HOME"] = "relative/path"
	lookup := testLookup(env)
	got, err := ResolvePaths(lookup)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}
	for _, path := range []string{got.ConfigPath, got.DataDir} {
		if path == "" {
			continue
		}
		if filepath.IsAbs(path) && strings.Contains(path, "relative") && !strings.HasPrefix(path, home) {
			t.Errorf("path %q uses the relative XDG value, want it ignored", path)
		}
		if runtime.GOOS != "windows" && !strings.HasPrefix(path, home) {
			t.Errorf("path %q must fall back to %q when the XDG value is relative", path, home)
		}
	}
}

func TestResolvePathsFallsBackToHomeDotConfigAndDotLocalShare(t *testing.T) {
	// A temporary HOME with neither XDG variable set: the fallback is the
	// conventional ~/.config and ~/.local/share.
	home := t.TempDir()
	env := baseEnv()
	env["HOME"] = home
	lookup := testLookup(env)

	got, err := ResolvePaths(lookup)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	if runtime.GOOS == "windows" {
		// On Windows the fallback is %AppData%, not a dot directory; the
		// POSIX fallback is covered directly by TestUnixBaseFallback.
		wantConfig := filepath.Join(`C:\AppData`, "tramites-cli", "config.toml")
		wantData := filepath.Join(`C:\AppData`, "tramites-cli")
		if got.ConfigPath != wantConfig {
			t.Errorf("ConfigPath = %q, want %q", got.ConfigPath, wantConfig)
		}
		if got.DataDir != wantData {
			t.Errorf("DataDir = %q, want %q", got.DataDir, wantData)
		}
		return
	}
	wantConfig := filepath.Join(home, ".config", "tramites-cli", "config.toml")
	wantData := filepath.Join(home, ".local", "share", "tramites-cli")
	if got.ConfigPath != wantConfig {
		t.Errorf("ConfigPath = %q, want %q", got.ConfigPath, wantConfig)
	}
	if got.DataDir != wantData {
		t.Errorf("DataDir = %q, want %q", got.DataDir, wantData)
	}
}

func TestResolvePathsWindowsFallback(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows fallback only applies on Windows")
	}
	appData := t.TempDir()
	lookup := testLookup(map[string]string{"AppData": appData})

	got, err := ResolvePaths(lookup)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}
	if want := filepath.Join(appData, "tramites-cli", "config.toml"); got.ConfigPath != want {
		t.Errorf("ConfigPath = %q, want %q", got.ConfigPath, want)
	}
	if want := filepath.Join(appData, "tramites-cli"); got.DataDir != want {
		t.Errorf("DataDir = %q, want %q", got.DataDir, want)
	}
}

func TestResolvePathsFailsWithoutAnyBase(t *testing.T) {
	// No XDG variable and no HOME (or AppData on Windows) must be a loud
	// error, never a path relative to the working directory.
	lookup := testLookup(map[string]string{
		"HOME":         "",
		"AppData":      "",
		"LocalAppData": "",
	})
	if _, err := ResolvePaths(lookup); err == nil {
		t.Fatal("ResolvePaths() with no resolvable base directory, want error")
	}
}

// TestUnixBaseFallback exercises the POSIX fallback directly, so the Linux
// behaviour is covered even when the suite runs on Windows; without this, a
// POSIX-only regression would be invisible locally.
func TestUnixBaseFallbackDirect(t *testing.T) {
	// The XDG variable wins when it holds an absolute path.
	abs := t.TempDir()
	home := filepath.Join(string(filepath.Separator), "home", "test")
	got, err := unixBase(testLookup(map[string]string{
		"XDG_CONFIG_HOME": abs,
		"HOME":            home,
	}), "XDG_CONFIG_HOME", ".config")
	if err != nil {
		t.Fatalf("unixBase() error = %v", err)
	}
	if got != abs {
		t.Errorf("unixBase() = %q, want %q", got, abs)
	}

	// HOME plus the conventional suffix is the fallback.
	got, err = unixBase(testLookup(map[string]string{"HOME": home}),
		"XDG_DATA_HOME", filepath.Join(".local", "share"))
	if err != nil {
		t.Fatalf("unixBase() fallback error = %v", err)
	}
	if want := filepath.Join(home, ".local", "share"); got != want {
		t.Errorf("unixBase() fallback = %q, want %q", got, want)
	}

	// With neither set there is no base to guess from, and it must say so.
	if _, err := unixBase(testLookup(nil), "XDG_DATA_HOME", ".config"); err == nil {
		t.Fatal("unixBase() without XDG nor HOME, want an error")
	}
}

func TestOSEnvReadsTheProcessEnvironment(t *testing.T) {
	t.Setenv("TRAMITES_CONFIG_ENV_PROBE", "probe-value")
	if got := OSEnv("TRAMITES_CONFIG_ENV_PROBE"); got != "probe-value" {
		t.Errorf("OSEnv() = %q, want %q", got, "probe-value")
	}
	if got := OSEnv("TRAMITES_CONFIG_ENV_PROBE_UNSET"); got != "" {
		t.Errorf("OSEnv() of an unset variable = %q, want empty", got)
	}
}

func TestEnsureDirsCreatesDirectoriesWith0700(t *testing.T) {
	base := t.TempDir()
	env := baseEnv()
	env["XDG_CONFIG_HOME"] = filepath.Join(base, "config")
	env["XDG_DATA_HOME"] = filepath.Join(base, "data")
	paths, err := ResolvePaths(testLookup(env))
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs() error = %v", err)
	}

	dirs := []string{filepath.Dir(paths.ConfigPath), paths.DataDir}
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("directory %s was not created: %v", dir, err)
		}
		if !info.IsDir() {
			t.Errorf("%s is not a directory", dir)
		}
		if runtime.GOOS == "windows" {
			continue // POSIX permission bits do not exist on Windows.
		}
		if perm := info.Mode().Perm(); perm != 0o700 {
			t.Errorf("directory %s has mode %04o, want 0700", dir, perm)
		}
	}

	// Idempotent: a second call must not fail.
	if err := paths.EnsureDirs(); err != nil {
		t.Errorf("second EnsureDirs() error = %v", err)
	}
}
