package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	SteamAPIKey string `json:"steam_api_key"`
	SteamID     string `json:"steam_id"`
	HideInfo    bool   `json:"hide_info,omitempty"` // mask the profile name, avatar and IDs on screen
	Language    string `json:"language,omitempty"`  // UI language: "en", "tr", "de", "fr", "es", "ru", "it" or "uk"; empty means English
	// How dates and numbers are shown; empty means detected from the system
	TimeZone      string `json:"time_zone,omitempty"`      // IANA name, e.g. "America/New_York"
	DateFormat    string `json:"date_format,omitempty"`    // "dmy", "mdy" or "ymd"
	TimeFormat    string `json:"time_format,omitempty"`    // "24" or "12"
	NumberFormat  string `json:"number_format,omitempty"`  // "comma" (1,234.5), "dot" (1.234,5) or "space" (1 234,5)
	PercentFormat string `json:"percent_format,omitempty"` // "after" (41%), "before" (%41) or "space" (41 %)
}

// configPath returns %AppData%\akron\config.json on Windows, ~/.config/akron/config.json on Linux.
func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "akron", "config.json"), nil
}

// loadConfig returns an empty Config if the file doesn't exist yet.
func loadConfig() (Config, error) {
	var cfg Config
	path, err := configPath()
	if err != nil {
		return cfg, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	return cfg, json.Unmarshal(data, &cfg)
}

func saveConfig(cfg Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
