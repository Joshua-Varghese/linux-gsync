package gui

import (
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/Joshua-Varghese/linux-gsync/pkg/config"
	"github.com/Joshua-Varghese/linux-gsync/pkg/rclone"
	gdriveSync "github.com/Joshua-Varghese/linux-gsync/pkg/sync"
)

func ShowSettingsWindow(app fyne.App, rcd *rclone.Daemon, cfg *config.Config, engine *gdriveSync.Engine) {
	w := app.NewWindow("linuxgsync Settings")
	w.Resize(fyne.NewSize(500, 420))

	// --- Google Drive Auth Section ---
	authStatusLabel := widget.NewLabel("Checking Google Drive connection...")

	authBtn := widget.NewButton("Authenticate Google Drive", func() {
		authStatusLabel.SetText("Authenticating...")
		go func() {
			_, err := rcd.Call("config/create", map[string]interface{}{
				"name": cfg.RemoteName,
				"type": "drive",
				"parameters": map[string]string{
					"scope": "drive",
				},
			})
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, w)
					authStatusLabel.SetText("Authentication failed.")
					return
				}
				authStatusLabel.SetText("Successfully connected to Google Drive!")
			})
		}()
	})
	authBtn.Disable()

	go func() {
		hasRemote, err := rcd.HasRemote(cfg.RemoteName)
		if err != nil {
			log.Printf("Failed to check remote: %v", err)
			return
		}
		fyne.Do(func() {
			if hasRemote {
				authStatusLabel.SetText("Google Drive is connected.")
			} else {
				authStatusLabel.SetText("Google Drive not connected.")
				authBtn.Enable()
			}
		})
	}()

	// --- Mount Point Section ---
	mountPointText := config.DefaultMountPoint()
	if cfg.MountPoint != "" {
		mountPointText = cfg.MountPoint
	}
	mountPointEntry := widget.NewEntry()
	mountPointEntry.SetText(mountPointText)

	selectMountBtn := widget.NewButton("Browse...", func() {
		dialog.ShowFolderOpen(func(lu fyne.ListableURI, err error) {
			if err != nil || lu == nil {
				return
			}
			mountPointEntry.SetText(lu.Path())
		}, w)
	})

	saveMountBtn := widget.NewButton("Save Mount Point", func() {
		cfg.MountPoint = mountPointEntry.Text
		if err := cfg.Save(); err != nil {
			dialog.ShowError(err, w)
			return
		}
		dialog.ShowInformation("Saved", fmt.Sprintf("Mount point set to:\n%s", cfg.MountPoint), w)
	})

	// --- Mount/Unmount Controls ---
	mountStatusLabel := widget.NewLabel(fmt.Sprintf("Status: %s", engine.GetStatus()))

	mountBtn := widget.NewButton("Mount Google Drive", func() {
		cfg.MountPoint = mountPointEntry.Text
		cfg.Save()
		go func() {
			err := engine.Mount()
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, w)
				}
				mountStatusLabel.SetText(fmt.Sprintf("Status: %s", engine.GetStatus()))
			})
		}()
	})

	unmountBtn := widget.NewButton("Unmount Google Drive", func() {
		go func() {
			err := engine.Unmount()
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, w)
				}
				mountStatusLabel.SetText(fmt.Sprintf("Status: %s", engine.GetStatus()))
			})
		}()
	})

	// --- Interactive Pull ---
	interactivePullBtn := widget.NewButton("Interactive Pull (Compare Files)", func() {
		if cfg.MountPoint == "" {
			dialog.ShowInformation("Not Configured", "Please set a mount point first.", w)
			return
		}
		ShowInteractivePullWindow(app, rcd, cfg)
	})

	// --- Layout ---
	content := container.NewVBox(
		widget.NewLabelWithStyle("Google Drive Authentication", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		authStatusLabel,
		authBtn,

		widget.NewSeparator(),

		widget.NewLabelWithStyle("Mount Point (Virtual Disk)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("Google Drive will appear as a folder at this location:"),
		container.NewBorder(nil, nil, nil, selectMountBtn, mountPointEntry),
		saveMountBtn,

		widget.NewSeparator(),

		widget.NewLabelWithStyle("Mount Controls", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		mountStatusLabel,
		container.NewGridWithColumns(2, mountBtn, unmountBtn),

		widget.NewSeparator(),

		widget.NewLabelWithStyle("Tools", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		interactivePullBtn,
	)

	w.SetContent(container.NewVScroll(content))
	w.Show()
}
