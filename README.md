# linuxgsync

A Linux-native GUI for Google Drive synchronization built using Fyne and `rclone rcd`.

## Project Structure
- `main.go`: Entry point for the Fyne system tray application and background daemon.
- `com.github.linuxgsync.yml`: Flatpak manifest for building the package on Fedora/Linux.

## Building
You can run this project locally using standard Go commands:
```bash
go run .
```

To build a Flatpak:
```bash
flatpak-builder build-dir com.github.linuxgsync.yml --force-clean
```
