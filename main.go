package main

import (
	"context"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"github.com/Joshua-Varghese/linux-gsync/pkg/gui"
	"github.com/Joshua-Varghese/linux-gsync/pkg/rclone"
)

func main() {
	// Start the rclone daemon in the background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rcd, err := rclone.StartDaemon(ctx)
	if err != nil {
		log.Fatalf("Failed to start rclone daemon: %v", err)
	}
	defer rcd.Stop()

	a := app.NewWithID("com.github.linuxgsync")
	a.SetIcon(theme.FyneLogo()) // Placeholder icon

	// We need a desktop app to use the system tray
	desk, ok := a.(desktop.App)
	if !ok {
		log.Fatal("This application requires a desktop environment with system tray support")
	}

	// Define tray menu items
	statusItem := fyne.NewMenuItem("Status: Idle", nil)
	statusItem.Disabled = true // Just for displaying status

	settingsItem := fyne.NewMenuItem("Settings", func() {
		gui.ShowSettingsWindow(a, rcd)
	})

	pauseItem := fyne.NewMenuItem("Pause Sync", func() {
		log.Println("Pause Sync clicked")
		// TODO: Implement pause logic via rclone rc
	})

	resumeItem := fyne.NewMenuItem("Resume Sync", func() {
		log.Println("Resume Sync clicked")
		// TODO: Implement resume logic via rclone rc
	})

	// Add the menu
	menu := fyne.NewMenu("linuxgsync",
		statusItem,
		fyne.NewMenuItemSeparator(),
		settingsItem,
		fyne.NewMenuItemSeparator(),
		pauseItem,
		resumeItem,
	)

	desk.SetSystemTrayMenu(menu)

	// Open the Settings window on startup so the GUI is accessible even if GNOME system tray DBus watcher is inactive
	gui.ShowSettingsWindow(a, rcd)

	// Run the Fyne event loop
	a.Run()
}
