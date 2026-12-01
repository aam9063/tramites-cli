// Package config owns the XDG paths and the TOML configuration of
// tramites-cli (docs/ARRANQUE.md §7, §14 CORE-02).
//
// It resolves the config and data directories honouring XDG_CONFIG_HOME
// and XDG_DATA_HOME with their conventional fallbacks, stores the
// named sets of user-added non-working days of §5.3 under
// [calendarios.<name>], and writes the file atomically: a temporary in
// the same directory, fsync, rename, fsync of the directory. The config
// file is 0600 and its directory 0700. Nothing happens at import time:
// paths are resolved and directories created only when a caller asks.
//
// It is data only: the deadline engine and the calendar meanings live in
// internal/plazos and internal/calendar. A user-fixable defect in the
// file is a usage error (exit 2) built with internal/errs.
package config
