package main

import (
	"context"
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"github.com/Joshua-Varghese/linux-gsync/pkg/config"
	"github.com/Joshua-Varghese/linux-gsync/pkg/gui"
	"github.com/Joshua-Varghese/linux-gsync/pkg/rclone"
	gdriveSync "github.com/Joshua-Varghese/linux-gsync/pkg/sync"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.Load()
	if err != nil {
		log.Printf("Failed to load config: %v", err)
	}

	// 2. Start the rclone daemon in the background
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
	statusItem.Disabled = true

	// 3. Create Sync Engine
	var menu *fyne.Menu
	engine := gdriveSync.NewEngine(rcd, cfg, func(status gdriveSync.Status) {
		fyne.Do(func() {
			statusItem.Label = fmt.Sprintf("Status: %s", status)
			if menu != nil {
				menu.Refresh()
			}
		})
	})
	engine.Start(ctx)

	settingsItem := fyne.NewMenuItem("Settings", func() {
		gui.ShowSettingsWindow(a, rcd, cfg)
	})

	syncNowItem := fyne.NewMenuItem("Sync Now", func() {
		go engine.PerformSync()
	})

	pauseItem := fyne.NewMenuItem("Pause Sync", func() {
		engine.Pause()
	})

	resumeItem := fyne.NewMenuItem("Resume Sync", func() {
		engine.Resume()
	})

	// Add the menu
	menu = fyne.NewMenu("linuxgsync",
		statusItem,
		fyne.NewMenuItemSeparator(),
		syncNowItem,
		settingsItem,
		fyne.NewMenuItemSeparator(),
		pauseItem,
		resumeItem,
	)

	desk.SetSystemTrayMenu(menu)

	// Always open the Settings window on startup so the application window appears
	gui.ShowSettingsWindow(a, rcd, cfg)

	// Run the Fyne event loop
	a.Run()
}
