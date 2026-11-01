package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// hiddenPath returns %AppData%\akron\hidden_<steamid>.json on Windows, ~/.config/akron/hidden_<steamid>.json on Linux.
// It lives next to the config, so "Clear cache" doesn't erase it. steamID must already be validated.
func hiddenPath(steamID string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "akron", "hidden_"+steamID+".json"), nil
}

// loadHidden returns the appids the user hid from the Almost Perfect list (none if the file doesn't exist yet).
func loadHidden(steamID string) ([]int, error) {
	path, err := hiddenPath(steamID)
	if err != nil {
		return nil, err
	}
	hidden := []int{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return hidden, nil
	}
	if err != nil {
		return nil, err
	}
	return hidden, json.Unmarshal(data, &hidden)
}

// hiddenMu keeps quick clicks on several games from overwriting each other's change
var hiddenMu sync.Mutex

func setHidden(steamID string, appID int, hide bool) error {
	hiddenMu.Lock()
	defer hiddenMu.Unlock()
	hidden, err := loadHidden(steamID)
	if err != nil {
		return err
	}
	hidden = slices.DeleteFunc(hidden, func(id int) bool { return id == appID })
	if hide {
		hidden = append(hidden, appID)
	}
	path, err := hiddenPath(steamID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(hidden)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
