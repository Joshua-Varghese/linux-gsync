# linuxgsync MVP Implementation Plan

This is the living document for the `linuxgsync` MVP, a Linux-only application that provides background synchronization between a local directory and Google Drive, complete with a system tray GUI.

## Architecture & Technical Decisions

1. **Rclone Integration (`rclone rcd`)**
   - We will run the `rclone rcd` (Remote Control API daemon) as a subprocess managed by our Go application. 
   - Security: The daemon will be bound exclusively to `localhost` (or a unix socket) with authentication to ensure there are no external security vulnerabilities. We will interact with it via HTTP/JSON.
2. **GUI Framework (Fyne)**
   - We will use **Fyne** for the GUI and system tray. Fyne compiles directly to native graphics APIs (OpenGL/Vulkan) and avoids heavy web dependencies (like WebKit required by Wails). This makes it significantly easier to package into a **Flatpak** for Fedora Linux.
3. **Sync Strategy**
   - **Polling Strategy:** Bidirectional sync will run on a polling interval. We will implement robust error handling (try/catch equivalents in Go) to safely handle API rate limits, upload/download errors, and network disconnects.
   - **Interactive Pull (Manual Mode):** We will implement a GitHub-style "pull" feature. When invoked, the app will perform a dry-run to detect changes. It will present a side-by-side/list view of differing files, allowing the user to select which remote changes to keep (batch update) before actually downloading them.
4. **Authentication**
   - The application will guide the user through the Google Drive OAuth flow directly using the `rclone` config API, rather than relying on the user doing it in the CLI beforehand.
5. **Daemonization**
   - The core logic will be designed to run as a `systemd` user service for background execution, with the GUI communicating with this background service.

## Phased Implementation Steps

### Phase 1: Core Setup & GUI Shell
- Clean up existing Wails3 files and finalize Fyne project structure.
- Create the basic Fyne system tray app with Status, Pause, Resume, and Quit options.
- Create the Flatpak manifest (`com.github.linuxgsync.yml`) to ensure we test packaging early.

### Phase 2: Rclone Daemon Integration & Auth
- Implement Go logic to start and monitor the `rclone rcd` process securely.
- Build the GUI screens to configure Google Drive OAuth through the rclone RC API.
- Allow user to select the local sync directory.

### Phase 3: Sync Engine
- Implement the polling loop using `rclone sync`/`bisync` RC commands.
- Add error handling and desktop notifications (e.g., via `notify-send`) for sync failures.
- Connect the Pause/Resume tray buttons to the polling loop.

### Phase 4: Interactive Pull (Diff View)
- Implement a dry-run feature to fetch the list of changed files.
- Build a Fyne window to display files side-by-side or in a list format, showing Local vs Google Drive changes.
- Allow users to select files to download/overwrite and execute the batch sync.
