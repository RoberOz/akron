package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// hiddenGames are the games the user hid from the Almost Perfect list (appid → Unix time hidden).
type hiddenGames map[int]int64

// hiddenPath returns %AppData%\akron\hidden_<steamid>.json on Windows, ~/.config/akron/hidden_<steamid>.json on Linux.
// It lives next to the config, so "Clear cache" doesn't erase it. steamID must already be validated.
func hiddenPath(steamID string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "akron", "hidden_"+steamID+".json"), nil
}

// hiddenMu keeps quick clicks on several games, or a page load, from overwriting each other's change
var hiddenMu sync.Mutex

// loadHidden returns the hidden games (none if the file doesn't exist yet).
func loadHidden(steamID string) (hiddenGames, error) {
	hiddenMu.Lock()
	defer hiddenMu.Unlock()
	return readHidden(steamID)
}

func readHidden(steamID string) (hiddenGames, error) {
	path, err := hiddenPath(steamID)
	if err != nil {
		return nil, err
	}
	hidden := hiddenGames{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return hidden, nil
	}
	if err != nil {
		return nil, err
	}
	if json.Unmarshal(data, &hidden) == nil {
		return hidden, nil
	}
	// Older versions saved only the appids; those games count as hidden now, saved once so the date stays
	var appIDs []int
	if err := json.Unmarshal(data, &appIDs); err != nil {
		return nil, err
	}
	now := time.Now().Unix()
	for _, id := range appIDs {
		hidden[id] = now
	}
	return hidden, writeHidden(steamID, hidden)
}

func writeHidden(steamID string, hidden hiddenGames) error {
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

func setHidden(steamID string, appID int, hide bool) error {
	hiddenMu.Lock()
	defer hiddenMu.Unlock()
	hidden, err := readHidden(steamID)
	if err != nil {
		return err
	}
	if hide {
		hidden[appID] = time.Now().Unix()
	} else {
		delete(hidden, appID)
	}
	return writeHidden(steamID, hidden)
}
