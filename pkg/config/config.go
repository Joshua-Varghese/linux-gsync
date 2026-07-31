package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	MountPoint string `json:"mount_point"` // Where Google Drive appears (e.g. ~/GoogleDrive)
	RemoteName string `json:"remote_name"` // rclone remote name (default: gdrive)
}

func GetConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "linuxgsync", "config.json")
}

func DefaultMountPoint() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, "GoogleDrive")
}

func Load() (*Config, error) {
	path := GetConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return &Config{
			MountPoint: "",
			RemoteName: "gdrive",
		}, nil
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.RemoteName == "" {
		cfg.RemoteName = "gdrive"
	}

	return &cfg, nil
}

func (c *Config) Save() error {
	path := GetConfigPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
