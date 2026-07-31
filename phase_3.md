# Phase 3: Virtual Disk Mount (Refactored)

- [x] Replace destructive `sync/sync` engine with `rclone mount` FUSE virtual disk.
- [x] Implement `mount/mount` and `mount/unmount` via RC API.
- [x] Mount/Unmount controls in Settings GUI.
- [x] Pause = Unmount, Resume = Remount.
- [x] FUSE dependency check at startup.
- [x] Clean unmount on application exit.
- [x] Graceful system tray fallback (no crash on GNOME without AppIndicator).
