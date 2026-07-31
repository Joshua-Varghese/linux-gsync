# Refactor Log

## 2026-07-31: Phase 3 & 4 Rewrite

### Problems Identified
1. **Destructive sync:** `sync/sync` was overwriting Google Drive with local files without permission. `sync/bisync` kept aborting with 500 errors.
2. **Broken diff:** `operations/check` doesn't work as used via the RC API. Diff view always showed "no differences."
3. **Broken tray:** Fedora GNOME doesn't have AppIndicator. Fyne's systray crashes silently.
4. **No virtual disk:** User wanted Google Drive to appear as a local directory without consuming disk. Original design was a destructive copy loop.

### Changes Made
- [x] Replace sync engine with `rclone mount` (FUSE virtual disk)
- [x] Fix diff view to use `operations/list` comparison
- [x] Fix `CopySelectedFiles` RC parameter names (`srcRemote`/`dstRemote`)
- [x] Add graceful tray fallback (no crash on GNOME without AppIndicator)
- [x] Update Flatpak manifest with `--device=fuse`, tray D-Bus, and notification D-Bus
- [x] Update config to use `MountPoint` instead of `LocalPath` + `Interval`
- [x] Add FUSE dependency check at startup (`fusermount3`/`fusermount`)
- [x] Clean unmount on app exit via `Lifecycle().SetOnStopped`
- [x] All auth button callbacks now run in goroutines with `fyne.Do` for thread safety
- [x] Build compiles clean

### Files Changed
| File | Change |
|------|--------|
| `pkg/config/config.go` | `LocalPath`+`Interval` → `MountPoint` |
| `pkg/sync/engine.go` | Destructive sync loop → `mount/mount` + `mount/unmount` |
| `pkg/sync/diff.go` | Broken `operations/check` → two `operations/list` calls + Go-side diff |
| `pkg/gui/settings.go` | New mount point config, Mount/Unmount buttons, engine integration |
| `pkg/gui/diff.go` | Folder picker, real diff results, file size display, status badges |
| `main.go` | FUSE check, graceful tray fallback, clean shutdown |
| `com.github.linuxgsync.yml` | Added `--device=fuse`, tray/notification D-Bus permissions |