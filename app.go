package main

import (
	"errors"
	"strings"
)

// App holds the methods exposed to the frontend.
type App struct{}

func NewApp() *App {
	return &App{}
}

type SetupStatus struct {
	HasAPIKey  bool `json:"hasApiKey"`
	HasProfile bool `json:"hasProfile"`
}

// GetSetupStatus reports which setup steps are done. The key itself is never sent to the frontend.
func (a *App) GetSetupStatus() (SetupStatus, error) {
	cfg, err := loadConfig()
	if err != nil {
		return SetupStatus{}, err
	}
	return SetupStatus{HasAPIKey: cfg.SteamAPIKey != "", HasProfile: cfg.SteamID != ""}, nil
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

// FindProfile looks up a profile so the user can confirm it before it's saved.
func (a *App) FindProfile(input string) (Profile, error) {
	key, err := loadAPIKey()
	if err != nil {
		return Profile{}, err
	}
	steamID, err := resolveSteamID(key, input)
	if err != nil {
		return Profile{}, err
	}
	return getProfile(key, steamID)
}

func (a *App) SaveProfile(steamID string) error {
	if !steamIDPattern.MatchString(steamID) {
		return errors.New("Invalid SteamID64.")
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.SteamID = steamID
	return saveConfig(cfg)
}

func loadAPIKey() (string, error) {
	cfg, err := loadConfig()
	if err != nil {
		return "", err
	}
	if cfg.SteamAPIKey == "" {
		return "", errors.New("No API key saved.")
	}
	key, err := unprotectSecret(cfg.SteamAPIKey)
	if err != nil {
		return "", errors.New("Could not decrypt the saved API key.")
	}
	return key, nil
}
