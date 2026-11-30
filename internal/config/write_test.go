package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// tempDirs reports whether dir holds any temporary-save leftover: a hidden
// dot-prefixed entry ending in .tmp, the shape Save's temp name uses.
func tempLeftovers(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	var leftovers []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") && strings.HasSuffix(e.Name(), ".tmp") {
			leftovers = append(leftovers, e.Name())
		}
	}
	return leftovers
}

func userDaysConfig() *Config {
	return &Config{
		Calendars: map[string]CalendarDays{
			"alicante": daySet(MustDate(2027, time.March, 19), MustDate(2027, time.June, 24)),
		},
	}
}

// TestSaveAtomicWriteShape is the happy path: exactly the config file lands
// in the directory and no temporary is left behind.
func TestSaveAtomicWriteShape(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	if err := Save(path, userDaysConfig()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read saved config: %v", err)
	}
	for _, want := range []string{
		"[calendarios.alicante]",
		"days = ['2027-03-19', '2027-06-24']",
	} {
		if !strings.Contains(string(content), want) {
			t.Errorf("saved config does not contain %q;\n%s", want, content)
		}
	}
	if leftovers := tempLeftovers(t, dir); len(leftovers) != 0 {
		t.Errorf("temporary files left behind: %v", leftovers)
	}
}

func TestSavePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := Save(path, userDaysConfig()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not exist on Windows; ACLs govern access there")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat saved file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("saved file mode = %04o, want 0600", perm)
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat config dir: %v", err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0o700 {
		t.Errorf("existing config dir mode = %04o, want it untouched at 0700", perm)
	}
}

func TestSaveCreatesMissingDirectoryWith0700(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "nested", "deeper", "config.toml")

	if err := Save(path, userDaysConfig()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("saved file missing: %v", err)
	}

	if runtime.GOOS == "windows" {
		return // POSIX permission bits do not exist on Windows.
	}
	info, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatalf("stat created dir: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Errorf("created directory mode = %04o, want 0700", perm)
	}
}

func TestSaveOverwritesExistingConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := Save(path, userDaysConfig()); err != nil {
		t.Fatalf("first Save() error = %v", err)
	}

	second := &Config{Calendars: map[string]CalendarDays{
		"alicante": daySet(MustDate(2027, time.March, 19)),
		"toledo":   daySet(MustDate(2027, time.October, 12)),
	}}
	if err := Save(path, second); err != nil {
		t.Fatalf("second Save() error = %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() after second save: %v", err)
	}
	if len(got.Calendars) != 2 {
		t.Fatalf("loaded sets = %v, want exactly the second save's two", got.Calendars)
	}
	if leftovers := tempLeftovers(t, dir); len(leftovers) != 0 {
		t.Errorf("temporary files left behind: %v", leftovers)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	want := userDaysConfig()
	if err := Save(path, want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got.Calendars) != len(want.Calendars) {
		t.Fatalf("round trip has %d sets, want %d", len(got.Calendars), len(want.Calendars))
	}
	for name, wantSet := range want.Calendars {
		gotSet := got.Calendars[name]
		if len(gotSet.Days) != len(wantSet.Days) {
			t.Errorf("set %q round trip = %v, want %v", name, gotSet.Days, wantSet.Days)
			continue
		}
		for i, d := range wantSet.Days {
			if gotSet.Days[i] != d {
				t.Errorf("set %q days[%d] round trip = %v, want %v", name, i, gotSet.Days[i], d)
			}
		}
	}
}

// TestSaveRefusesNilConfiguration: a nil config is a caller bug, never a
// silent no-op writing an empty file over a good one.
func TestSaveRefusesNilConfiguration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := Save(path, nil); err == nil {
		t.Fatal("Save(path, nil) = nil error, want a loud refusal")
	}
}

// TestSaveRenameFailureProvoked is the provoked rename failure the atomic-write
// contract protects against by making the target a directory: os.Rename over
// it fails on every platform. The directory must survive untouched (the
// rename must not have clobbered anything) and no temporary file may remain.
func TestSaveRenameFailureProvoked(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker.toml")
	if err := os.Mkdir(blocker, 0o700); err != nil {
		t.Fatalf("mkdir blocker: %v", err)
	}

	if err := Save(blocker, userDaysConfig()); err == nil {
		t.Fatal("Save over a directory target = nil error, want the rename to fail")
	}

	info, err := os.Stat(blocker)
	if err != nil || !info.IsDir() {
		t.Errorf("blocker must survive as a directory, got %v (%v)", info, err)
	}
	if leftovers := tempLeftovers(t, dir); len(leftovers) != 0 {
		t.Errorf("temporary files left behind after the failed rename: %v", leftovers)
	}
}

// TestSaveFailureKeepsPreviousFileIntact proves the second half of the
// atomic-write contract: when the write cannot complete after the old file
// exists, the old file is still byte-identical and no temporary is left.
// The provocation is platform-specific because a rename that cannot happen
// is caused by the OS:
//
//   - Windows: the destination is held open by another writer, which makes
//     MoveFileEx fail with a sharing violation.
//   - Other systems: the directory is made read-only, so creating the
//     temporary file in it fails.
func TestSaveFailureKeepsPreviousFileIntact(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	previous := []byte("[calendarios.alicante]\ndays = ['2027-03-19']\n")
	if err := os.WriteFile(path, previous, 0o600); err != nil {
		t.Fatalf("write previous config: %v", err)
	}

	var provoke func()
	switch runtime.GOOS {
	case "windows":
		provoke = func() {
			// Hold the destination open: MoveFileEx cannot replace a file
			// another process has open without FILE_SHARE_DELETE.
			f, err := os.OpenFile(path, os.O_RDWR, 0o600)
			if err != nil {
				t.Fatalf("open destination: %v", err)
			}
			defer f.Close()
			attemptSaveOverOpenFile(t, path, previous)
		}
	default:
		provoke = func() { attemptSaveOntoReadOnlyDir(t, dir, path, previous) }
	}
	provoke()
}

func attemptSaveOverOpenFile(t *testing.T, path string, previous []byte) {
	if err := Save(path, userDaysConfig()); err == nil {
		// Undo risk: if this platform actually permits the replace, say so
		// loudly instead of silently passing a test that proves nothing.
		t.Skip("this platform permits replacing an open file; the atomicity assertion could not run")
	}
	assertPreviousIntact(t, path, previous)
}

func attemptSaveOntoReadOnlyDir(t *testing.T, dir, path string, previous []byte) {
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod dir: %v", err)
	}
	defer func() {
		// Restore so t.TempDir cleanup can remove the directory.
		_ = os.Chmod(dir, 0o700)
	}()

	if err := Save(path, userDaysConfig()); err == nil {
		t.Skip("the write into a read-only directory succeeded (running as root?); the assertion could not run")
	}
	assertPreviousIntact(t, path, previous)
}

func assertPreviousIntact(t *testing.T, path string, previous []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read previous config after failed Save: %v", err)
	}
	if string(got) != string(previous) {
		t.Errorf("previous config was damaged by the failed save:\n--- got ---\n%s\n--- want ---\n%s", got, previous)
	}
	if leftovers := tempLeftovers(t, filepath.Dir(path)); len(leftovers) != 0 {
		t.Errorf("temporary files left behind after the failed save: %v", leftovers)
	}
}

// TestSaveNarrowsAnExistingOpenDirectory: MkdirAll does not change a directory
// that already exists, so a config directory created 0755 by hand (or by an
// older version) would stay listable by others while the file inside is 0600.
// Save must narrow it.
func TestSaveNarrowsAnExistingOpenDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not exist on Windows")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "tramites-cli")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("pre-create dir: %v", err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatalf("chmod dir: %v", err)
	}
	path := filepath.Join(dir, "config.toml")

	if err := Save(path, userDaysConfig()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat dir: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Errorf("directory permissions = %o, want 700: a config directory readable by others must be narrowed", got)
	}
}
