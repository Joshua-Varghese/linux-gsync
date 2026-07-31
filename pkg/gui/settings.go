package gui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/Joshua-Varghese/linux-gsync/pkg/config"
	"github.com/Joshua-Varghese/linux-gsync/pkg/rclone"
)

func ShowSettingsWindow(app fyne.App, rcd *rclone.Daemon, cfg *config.Config) {
	w := app.NewWindow("linuxgsync Settings")
	w.Resize(fyne.NewSize(450, 320))

	statusLabel := widget.NewLabel("Checking Google Drive connection...")
	
	authBtn := widget.NewButton("Authenticate Google Drive", func() {
		statusLabel.SetText("Authenticating...")
		// Call rclone rc config/create
		_, err := rcd.Call("config/create", map[string]interface{}{
			"name":       cfg.RemoteName,
			"type":       "drive",
			"parameters": map[string]string{
				"scope": "drive",
			},
		})

		if err != nil {
			dialog.ShowError(err, w)
			statusLabel.SetText("Authentication failed.")
			return
		}

		statusLabel.SetText("Successfully connected to Google Drive!")
	})
	authBtn.Disable()

	// Check if gdrive is already configured
	go func() {
		hasRemote, err := rcd.HasRemote(cfg.RemoteName)
		if err != nil {
			log.Printf("Failed to check remote: %v", err)
			return
		}
		fyne.Do(func() {
			if hasRemote {
				statusLabel.SetText("Google Drive is connected.")
			} else {
				statusLabel.SetText("Google Drive not connected.")
				authBtn.Enable()
			}
		})
	}()

	currentFolderText := "No sync folder selected"
	if cfg.LocalPath != "" {
		currentFolderText = cfg.LocalPath
	}
	folderLabel := widget.NewLabel(currentFolderText)

	selectFolderBtn := widget.NewButton("Select Local Sync Folder", func() {
		dialog.ShowFolderOpen(func(lu fyne.ListableURI, err error) {
			if err != nil || lu == nil {
				return
			}
			cfg.LocalPath = lu.Path()
			if err := cfg.Save(); err != nil {
				dialog.ShowError(err, w)
				return
			}
			folderLabel.SetText(cfg.LocalPath)
		}, w)
	})

	content := container.NewVBox(
		widget.NewLabelWithStyle("Google Drive Setup", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		statusLabel,
		authBtn,
		widget.NewSeparator(),
		widget.NewLabelWithStyle("Local Folder Setup", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		folderLabel,
		selectFolderBtn,
	)

	w.SetContent(content)
	w.Show()
}
