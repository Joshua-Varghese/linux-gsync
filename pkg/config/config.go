package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	LocalPath  string `json:"local_path"`
	RemoteName string `json:"remote_name"`
	Interval   int    `json:"interval_seconds"` // Default 30s
}

func GetConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "linuxgsync", "config.json")
}

func Load() (*Config, error) {
	path := GetConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		// Return default config if file doesn't exist
		return &Config{
			LocalPath:  "",
			RemoteName: "gdrive",
			Interval:   30,
		}, nil
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.RemoteName == "" {
		cfg.RemoteName = "gdrive"
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 30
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
