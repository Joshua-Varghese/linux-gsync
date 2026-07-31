package notify

import (
	"log"
	"os/exec"
)

// Send Notification via notify-send on Linux
func Send(title, message string) {
	cmd := exec.Command("notify-send", "-a", "linuxgsync", title, message)
	if err := cmd.Run(); err != nil {
		log.Printf("Failed to send desktop notification: %v", err)
	}
}
