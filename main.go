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
	// 0. Check FUSE is available
	if err := gdriveSync.CheckFUSE(); err != nil {
		log.Printf("WARNING: %v", err)
		// Don't fatal — still allow the GUI to open for configuration
	}

	// 1. Load Configuration
	cfg, err := config.Load()
	if err != nil {
		log.Printf("Failed to load config, using defaults: %v", err)
	}

	// 2. Start the rclone daemon in the background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rcd, err := rclone.StartDaemon(ctx)
	if err != nil {
		log.Fatalf("Failed to start rclone daemon: %v", err)
	}
	defer rcd.Stop()

	// 3. Create Fyne app
	a := app.NewWithID("com.github.linuxgsync")
	a.SetIcon(theme.FyneLogo()) // Placeholder icon

	// 4. Create mount engine
	statusItem := fyne.NewMenuItem("Status: Unmounted", nil)
	statusItem.Disabled = true

	var menu *fyne.Menu
	engine := gdriveSync.NewEngine(rcd, cfg, func(status gdriveSync.Status) {
		fyne.Do(func() {
			statusItem.Label = fmt.Sprintf("Status: %s", status)
			if menu != nil {
				menu.Refresh()
			}
		})
	})

	// 5. Set up system tray (graceful fallback if GNOME without AppIndicator)
	if desk, ok := a.(desktop.App); ok {
		settingsItem := fyne.NewMenuItem("Settings", func() {
			gui.ShowSettingsWindow(a, rcd, cfg, engine)
		})

		mountItem := fyne.NewMenuItem("Mount Google Drive", func() {
			go engine.Mount()
		})

		unmountItem := fyne.NewMenuItem("Unmount Google Drive", func() {
			go engine.Unmount()
		})

		diffItem := fyne.NewMenuItem("Compare Files (Diff)", func() {
			gui.ShowInteractivePullWindow(a, rcd, cfg)
		})

		menu = fyne.NewMenu("linuxgsync",
			statusItem,
			fyne.NewMenuItemSeparator(),
			mountItem,
			unmountItem,
			fyne.NewMenuItemSeparator(),
			diffItem,
			settingsItem,
		)

		desk.SetSystemTrayMenu(menu)
		log.Println("System tray menu registered successfully.")
	} else {
		log.Println("System tray not available — running in window-only mode.")
	}

	// 6. Always open the main settings window
	gui.ShowSettingsWindow(a, rcd, cfg, engine)

	// 7. Clean unmount on exit
	a.Lifecycle().SetOnStopped(func() {
		log.Println("Application stopping, unmounting...")
		engine.Unmount()
	})

	a.Run()
}
