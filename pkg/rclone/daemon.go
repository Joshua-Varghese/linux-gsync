package rclone

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os/exec"
	"time"
)

type Daemon struct {
	cmd      *exec.Cmd
	Port     int
	User     string
	Password string
	Client   *http.Client
}

func generateRandomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func StartDaemon(ctx context.Context) (*Daemon, error) {
	// For MVP, we will use a fixed port but random credentials for security.
	// In the future, we could find an open port dynamically.
	port := 55723
	user := generateRandomString(8)
	pass := generateRandomString(16)

	cmd := exec.CommandContext(ctx, "rclone", "rcd",
		"--rc-addr", fmt.Sprintf("127.0.0.1:%d", port),
		"--rc-user", user,
		"--rc-pass", pass,
	)

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start rclone rcd: %w", err)
	}

	d := &Daemon{
		cmd:      cmd,
		Port:     port,
		User:     user,
		Password: pass,
		Client:   &http.Client{Timeout: 10 * time.Second},
	}

	// Give it a moment to start up
	time.Sleep(1 * time.Second)

	return d, nil
}

func (d *Daemon) Stop() error {
	if d.cmd != nil && d.cmd.Process != nil {
		return d.cmd.Process.Kill()
	}
	return nil
}
