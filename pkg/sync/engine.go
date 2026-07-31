package sync

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Joshua-Varghese/linux-gsync/pkg/config"
	"github.com/Joshua-Varghese/linux-gsync/pkg/notify"
	"github.com/Joshua-Varghese/linux-gsync/pkg/rclone"
)

type Status string

const (
	StatusIdle    Status = "Idle"
	StatusSyncing Status = "Syncing..."
	StatusPaused  Status = "Paused"
	StatusError   Status = "Error"
)

type Engine struct {
	rcd            *rclone.Daemon
	cfg            *config.Config
	status         Status
	mu             sync.RWMutex
	onStatusChange func(Status)
	cancelFunc     context.CancelFunc
}

func NewEngine(rcd *rclone.Daemon, cfg *config.Config, onStatusChange func(Status)) *Engine {
	return &Engine{
		rcd:            rcd,
		cfg:            cfg,
		status:         StatusIdle,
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

func (e *Engine) Start(ctx context.Context) {
	subCtx, cancel := context.WithCancel(ctx)
	e.cancelFunc = cancel

	go func() {
		ticker := time.NewTicker(time.Duration(e.cfg.Interval) * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-subCtx.Done():
				return
			case <-ticker.C:
				if e.GetStatus() == StatusPaused {
					continue
				}
				e.PerformSync()
			}
		}
	}()
}

func (e *Engine) Pause() {
	e.setStatus(StatusPaused)
	notify.Send("linuxgsync", "Sync paused by user.")
}

func (e *Engine) Resume() {
	e.setStatus(StatusIdle)
	notify.Send("linuxgsync", "Sync resumed.")
	go e.PerformSync()
}

func (e *Engine) PerformSync() {
	if e.cfg.LocalPath == "" {
		return // Local path not set yet
	}

	e.setStatus(StatusSyncing)
	log.Println("Starting sync operation...")

	// Attempt bisync via rclone rc
	params := map[string]interface{}{
		"path1": e.cfg.LocalPath,
		"path2": fmt.Sprintf("%s:", e.cfg.RemoteName),
	}

	// Try bisync endpoint first
	_, err := e.rcd.Call("sync/bisync", params)
	if err != nil {
		// Fallback to sync endpoint (Local -> Remote) if bisync is unavailable or errors
		log.Printf("bisync failed or unavailable (%v), trying standard sync...", err)
		syncParams := map[string]interface{}{
			"srcFs": e.cfg.LocalPath,
			"dstFs": fmt.Sprintf("%s:", e.cfg.RemoteName),
		}
		_, err = e.rcd.Call("sync/sync", syncParams)
	}

	if err != nil {
		log.Printf("Sync failed: %v", err)
		e.setStatus(StatusError)
		notify.Send("Sync Error", fmt.Sprintf("Failed to sync files: %v", err))
		return
	}

	log.Println("Sync completed successfully.")
	e.setStatus(StatusIdle)
}
