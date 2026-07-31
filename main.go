package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
)

func main() {
	a := app.NewWithID("com.github.linuxgsync")
	a.SetIcon(theme.FyneLogo()) // Placeholder icon

	// We need a desktop app to use the system tray
	desk, ok := a.(desktop.App)
	if !ok {
		log.Fatal("This application requires a desktop environment with system tray support")
	}

	// Create a dummy window for now. A Fyne app typically needs at least one window to run properly,
	// or we can just rely on the tray. Some environments close if no window exists, 
	// but SetSystemTrayMenu allows background execution.
	// Actually we'll just not show a window by default and see if it runs.

	// Define tray menu items
	statusItem := fyne.NewMenuItem("Status: Idle", func() {
		log.Println("Status clicked")
	})
	statusItem.Disabled = true // Just for displaying status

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
		pauseItem,
		resumeItem,
	)

	desk.SetSystemTrayMenu(menu)

	// In Fyne, setting a system tray menu usually requires Run() to be called.
	// If no window is shown, the app will just sit in the tray.
	a.Run()
}
