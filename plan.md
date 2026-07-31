# linuxgsync MVP Implementation Plan (Revised)

## Architecture & Technical Decisions

1. **Rclone Integration (`rclone rcd`)** — via HTTP/JSON on localhost with random credentials.
2. **GUI Framework (Fyne)** — targeting Flatpak distribution on Fedora.
3. **Virtual Disk via `rclone mount`** — Google Drive appears as a FUSE mountpoint, zero local disk usage.
4. **Authentication** — OAuth flow handled through rclone RC API in the GUI.
5. **System Tray** — Bundle AppIndicator GNOME extension as a Flatpak dependency for tray support. Graceful fallback to GUI-only if tray unavailable.

## Refactor (Post-Phase 2)

The original Phase 3 (destructive sync) and Phase 4 (broken diff) are being replaced:

### What's Changing
- **REMOVE** destructive `sync/sync` and `sync/bisync` polling engine.
- **REPLACE** with `rclone mount` virtual disk via RC `mount/mount` endpoint.
- **FIX** diff view to use `operations/list` for actual remote file listing.
- **FIX** `CopySelectedFiles` to use correct RC parameter names.
- **FIX** system tray crash — graceful fallback + Flatpak AppIndicator bundling.
- **ADD** FUSE dependency check with user-friendly error messaging.

### New Phase 3: Virtual Disk Mount
- Mount Google Drive as FUSE filesystem via `mount/mount` RC call.
- Pause = unmount, Resume = remount.
- Show mount status in GUI.
- Config stores `MountPoint` instead of `LocalPath` + `Interval`.

### New Phase 4: Interactive Pull (Fixed)
- Use `operations/list` to compare remote vs local files.
- Fix `operations/copyfile` parameter names.
- Working diff GUI with real data.

## Flatpak Packaging
- Add `--device=fuse` to finish-args for FUSE support.
- Bundle `org.gnome.Shell.Extensions.AppIndicator` or document it as a runtime dependency.
