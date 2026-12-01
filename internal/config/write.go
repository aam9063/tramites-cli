package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/pelletier/go-toml/v2"
)

// Save writes cfg to path atomically: it serialises to a temporary file
// in the same directory (so the rename stays on one filesystem), fsyncs
// the file, closes it, sets 0600, renames over the target and fsyncs the
// directory so the rename itself survives a power cut. A crash mid-write
// therefore leaves either the old file or the new one, never half of
// either, and the deferred cleanup removes the temporary on every failure
// path after it has been created.
func Save(path string, cfg *Config) error {
	if cfg == nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot save a nil config to %s", path),
			"This is a programmer error: Save must receive a real configuration.")
	}
	// Never write a config this program would refuse to load: validation
	// first, serialisation after.
	if err := cfg.Validate(); err != nil {
		return err
	}
	data, err := toml.Marshal(cfg)
	if err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot serialise config for %s: %v", path, err),
			"This is a programmer error: the config must always be serialisable.")
	}

	dir := filepath.Dir(path)
	// The directory holds personal locations, so it must be private. MkdirAll
	// creates it 0700 but never narrows a directory that already exists (one
	// made by hand, or by an older version), and Load refuses a file wider
	// than 0600 while nobody was checking the directory. So: create, then
	// narrow if needed, and fail loudly if that is not possible.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot create the config directory %s: %v", dir, err),
			fmt.Sprintf("Check the permissions of the parent directories of %s.", path))
	}
	if err := ensurePrivateDir(dir); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot create the temporary file for %s: %v", path, err),
			fmt.Sprintf("Check that %s is writable.", dir))
	}
	tmpName := tmp.Name()
	// Best effort cleanup: after a successful rename this file no longer
	// exists and the removal fails silently.
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return errs.Internal(
			fmt.Sprintf("config: cannot write the temporary file for %s: %v", path, err),
			fmt.Sprintf("Check the free space of the disk holding %s.", dir))
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return errs.Internal(
			fmt.Sprintf("config: cannot flush the temporary file for %s: %v", path, err),
			fmt.Sprintf("Check the free space and health of the disk holding %s.", dir))
	}
	if err := tmp.Close(); err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot close the temporary file for %s: %v", path, err),
			fmt.Sprintf("Check the free space and health of the disk holding %s.", dir))
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot set 0600 on the temporary file for %s: %v", path, err),
			fmt.Sprintf("Check the permissions of the directory %s.", dir))
	}
	if err := os.Rename(tmpName, path); err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot replace %s atomically: %v", path, err),
			fmt.Sprintf("Check the permissions of the directory %s and that %s is not a directory or locked by another program.", dir, path))
	}
	return syncDir(dir)
}

// syncDir fsyncs the directory so the rename is durable. POSIX needs it
// for crash safety; on Windows a directory cannot be opened through
// os.Open, and the rename-on-Windows contract does not require this
// extra step, so it is skipped there.
func syncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot open the config directory %s for sync: %v", dir, err),
			fmt.Sprintf("Check the permissions of the directory %s.", dir))
	}
	defer d.Close()
	if err := d.Sync(); err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot sync the config directory %s: %v", dir, err),
			fmt.Sprintf("Check the health of the disk holding %s.", dir))
	}
	return nil
}

// ensurePrivateDir narrows an existing directory to 0700. On Windows the
// POSIX bits do not exist, so the check is skipped there for the same reason
// the permission tests are.
func ensurePrivateDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	info, err := os.Stat(dir)
	if err != nil {
		return errs.Internal(
			fmt.Sprintf("config: cannot stat the config directory %s: %v", dir, err),
			fmt.Sprintf("Check the permissions of %s.", dir))
	}
	if info.Mode().Perm()&0o077 == 0 {
		return nil
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return errs.Internal(
			fmt.Sprintf("config: the config directory %s is readable by others and cannot be narrowed: %v", dir, err),
			fmt.Sprintf("Run chmod 700 %s and try again.", dir))
	}
	return nil
}
