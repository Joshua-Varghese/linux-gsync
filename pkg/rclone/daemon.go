package rclone

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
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

func getFreePort() (int, error) {
	addr, err := net.ResolveTCPAddr("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func StartDaemon(ctx context.Context) (*Daemon, error) {
	port, err := getFreePort()
	if err != nil {
		// Fallback to default rclone rc port if finding free port fails
		port = 55723
	}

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
		Client:   &http.Client{Timeout: 0}, // No timeout for long sync operations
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
