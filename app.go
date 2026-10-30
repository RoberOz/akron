package main

import "strings"

// App holds the methods exposed to the frontend.
type App struct{}

func NewApp() *App {
	return &App{}
}

// HasAPIKey reports whether a key is already saved. The key itself is never sent to the frontend.
func (a *App) HasAPIKey() (bool, error) {
	cfg, err := loadConfig()
	if err != nil {
		return false, err
	}
	return cfg.SteamAPIKey != "", nil
}

func (a *App) SaveAPIKey(key string) error {
	key = strings.TrimSpace(key)
	if err := checkAPIKey(key); err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if cfg.SteamAPIKey, err = protectSecret(key); err != nil {
		return err
	}
	return saveConfig(cfg)
}
