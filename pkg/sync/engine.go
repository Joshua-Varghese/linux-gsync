package sync

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"

	"github.com/Joshua-Varghese/linux-gsync/pkg/config"
	"github.com/Joshua-Varghese/linux-gsync/pkg/notify"
	"github.com/Joshua-Varghese/linux-gsync/pkg/rclone"
)

type Status string

const (
	StatusUnmounted Status = "Unmounted"
	StatusMounting  Status = "Mounting..."
	StatusMounted   Status = "Mounted"
	StatusError     Status = "Error"
)

type Engine struct {
	rcd            *rclone.Daemon
	cfg            *config.Config
	status         Status
	mu             sync.RWMutex
	onStatusChange func(Status)
}

func NewEngine(rcd *rclone.Daemon, cfg *config.Config, onStatusChange func(Status)) *Engine {
	return &Engine{
		rcd:            rcd,
		cfg:            cfg,
		status:         StatusUnmounted,
		onStatusChange: onStatusChange,
	}
}

func (e *Engine) GetStatus() Status {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.status
}

func (e *Engine) setStatus(s Status) {
	e.mu.Lock()
	e.status = s
	e.mu.Unlock()

	if e.onStatusChange != nil {
		e.onStatusChange(s)
	}
}

// CheckFUSE verifies that FUSE is available on the system
func CheckFUSE() error {
	// Check if fusermount3 or fusermount exists
	if _, err := exec.LookPath("fusermount3"); err == nil {
		return nil
	}
	if _, err := exec.LookPath("fusermount"); err == nil {
		return nil
	}
	return fmt.Errorf("FUSE is not installed. Please install it:\n  sudo dnf install fuse3  (Fedora)\n  sudo apt install fuse3  (Debian/Ubuntu)")
}

// Mount mounts Google Drive as a virtual filesystem at the configured mount point
func (e *Engine) Mount() error {
	if e.cfg.MountPoint == "" {
		return fmt.Errorf("mount point not configured")
	}

	// Ensure mountpoint directory exists
	if err := os.MkdirAll(e.cfg.MountPoint, 0755); err != nil {
		return fmt.Errorf("failed to create mount point directory: %w", err)
	}

	e.setStatus(StatusMounting)
	log.Printf("Mounting %s: to %s", e.cfg.RemoteName, e.cfg.MountPoint)

	params := map[string]interface{}{
		"fs":         fmt.Sprintf("%s:", e.cfg.RemoteName),
		"mountPoint": e.cfg.MountPoint,
		"mountOpt": map[string]interface{}{
			"AllowNonEmpty": true,
		},
		"vfsOpt": map[string]interface{}{
			"CacheMode": 2, // CacheMode "writes" — read on demand, cache writes
			"ReadAhead": 128 * 1024 * 1024, // 128MB read-ahead for performance
		},
	}

	_, err := e.rcd.Call("mount/mount", params)
	if err != nil {
		log.Printf("Mount failed: %v", err)
		e.setStatus(StatusError)
		notify.Send("Mount Error", fmt.Sprintf("Failed to mount Google Drive: %v", err))
		return err
	}

	log.Println("Google Drive mounted successfully.")
	e.setStatus(StatusMounted)
	notify.Send("linuxgsync", fmt.Sprintf("Google Drive mounted at %s", e.cfg.MountPoint))
	return nil
}

// Unmount cleanly unmounts the Google Drive FUSE filesystem
func (e *Engine) Unmount() error {
	if e.cfg.MountPoint == "" {
		return nil
	}

	log.Printf("Unmounting %s", e.cfg.MountPoint)

	params := map[string]interface{}{
		"mountPoint": e.cfg.MountPoint,
	}

	_, err := e.rcd.Call("mount/unmount", params)
	if err != nil {
		log.Printf("Unmount failed: %v", err)
		e.setStatus(StatusError)
		return err
	}

	log.Println("Google Drive unmounted.")
	e.setStatus(StatusUnmounted)
	notify.Send("linuxgsync", "Google Drive unmounted.")
	return nil
}

// Pause unmounts the virtual disk
func (e *Engine) Pause() {
	if err := e.Unmount(); err != nil {
		log.Printf("Failed to pause (unmount): %v", err)
	}
}

// Resume re-mounts the virtual disk
func (e *Engine) Resume() {
	if err := e.Mount(); err != nil {
		log.Printf("Failed to resume (mount): %v", err)
	}
}
