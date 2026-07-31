package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/Joshua-Varghese/linux-gsync/pkg/config"
	"github.com/Joshua-Varghese/linux-gsync/pkg/notify"
	"github.com/Joshua-Varghese/linux-gsync/pkg/rclone"
	gdriveSync "github.com/Joshua-Varghese/linux-gsync/pkg/sync"
)

func ShowInteractivePullWindow(app fyne.App, rcd *rclone.Daemon, cfg *config.Config) {
	w := app.NewWindow("Interactive Pull - Compare Files")
	w.Resize(fyne.NewSize(600, 450))

	statusLabel := widget.NewLabel("Fetching file lists from Google Drive and local disk...")

	// Let user pick which local folder to compare against
	localPathEntry := widget.NewEntry()
	localPathEntry.SetPlaceHolder("Local folder to compare (e.g. ~/Documents)")
	if cfg.MountPoint != "" {
		localPathEntry.SetText(cfg.MountPoint)
	}

	browseBtn := widget.NewButton("Browse...", func() {
		dialog.ShowFolderOpen(func(lu fyne.ListableURI, err error) {
			if err != nil || lu == nil {
				return
			}
			localPathEntry.SetText(lu.Path())
		}, w)
	})

	contentContainer := container.NewVBox(
		widget.NewLabelWithStyle("Compare Google Drive vs Local Folder", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("Select a local folder to compare against your Google Drive:"),
		container.NewBorder(nil, nil, nil, browseBtn, localPathEntry),
		statusLabel,
	)
	w.SetContent(contentContainer)
	w.Show()

	compareBtn := widget.NewButton("Compare Files", nil)
	compareBtn.OnTapped = func() {
		localPath := localPathEntry.Text
		if localPath == "" {
			dialog.ShowInformation("Missing Folder", "Please select a local folder to compare.", w)
			return
		}

		statusLabel.SetText("Comparing files...")
		compareBtn.Disable()

		go func() {
			diffs, err := gdriveSync.CheckDiff(rcd, localPath, cfg.RemoteName)
			fyne.Do(func() {
				compareBtn.Enable()

				if err != nil {
					dialog.ShowError(err, w)
					statusLabel.SetText("Comparison failed.")
					return
				}

				if len(diffs) == 0 {
					statusLabel.SetText("No differences found. Folders are in sync!")
					return
				}

				statusLabel.SetText(fmt.Sprintf("Found %d differences. Select files to pull from Google Drive:", len(diffs)))

				selectedFiles := make(map[string]bool)
				itemsBox := container.NewVBox()

				for _, diff := range diffs {
					filePath := diff.Path
					statusText := diff.Status
					sizeInfo := ""
					if diff.Remote != nil {
						sizeInfo = fmt.Sprintf(" (%s)", formatSize(diff.Remote.Size))
					}

					chk := widget.NewCheck(filePath+sizeInfo, func(checked bool) {
						selectedFiles[filePath] = checked
					})

					// Only pre-check "Remote Only" files (safe to pull)
					if statusText == "Remote Only" {
						chk.SetChecked(true)
						selectedFiles[filePath] = true
					}

					statusBadge := widget.NewLabel(fmt.Sprintf("[%s]", statusText))
					row := container.NewHBox(chk, statusBadge)
					itemsBox.Add(row)
				}

				scrollContainer := container.NewVScroll(itemsBox)
				scrollContainer.SetMinSize(fyne.NewSize(550, 250))

				pullBtn := widget.NewButton("Pull Selected Files to Local", func() {
					var toPull []string
					for path, selected := range selectedFiles {
						if selected {
							toPull = append(toPull, path)
						}
					}

					if len(toPull) == 0 {
						dialog.ShowInformation("No Selection", "Please select at least one file to pull.", w)
						return
					}

					statusLabel.SetText(fmt.Sprintf("Pulling %d files...", len(toPull)))
					go func() {
						err := gdriveSync.CopySelectedFiles(rcd, localPath, cfg.RemoteName, toPull)
						fyne.Do(func() {
							if err != nil {
								dialog.ShowError(err, w)
								statusLabel.SetText("Pull failed for some files.")
								return
							}
							statusLabel.SetText("Pull completed successfully!")
							notify.Send("linuxgsync", fmt.Sprintf("Pulled %d files from Google Drive.", len(toPull)))
						})
					}()
				})

				contentContainer.Objects = []fyne.CanvasObject{
					widget.NewLabelWithStyle("Google Drive vs Local Diff", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
					statusLabel,
					scrollContainer,
					pullBtn,
				}
				contentContainer.Refresh()
			})
		}()
	}

	contentContainer.Add(compareBtn)
	contentContainer.Refresh()
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
