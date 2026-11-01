package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// perfectHistory remembers every game that was ever 100% for one profile (appid → Unix time first seen),
// so a game whose 100% is later broken by new achievements or sets can still be shown.
// It lives next to the config, not in the cache, so "Clear cache" doesn't erase it.
type perfectHistory map[int]int64

// historyPath returns %AppData%\akron\perfect_<steamid>.json on Windows, ~/.config/akron/perfect_<steamid>.json on Linux.
// steamID must already be validated, since it becomes part of the file name.
func historyPath(steamID string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "akron", "perfect_"+steamID+".json"), nil
}

// recordPerfect adds the games that are 100% now to the history, saves it if anything was added, and returns it.
func recordPerfect(steamID string, games []GameStats) (perfectHistory, error) {
	path, err := historyPath(steamID)
	if err != nil {
		return nil, err
	}
	h := perfectHistory{}
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(data, &h); err != nil {
			return nil, err
		}
	}

	added := false
	now := time.Now().Unix()
	for _, g := range games {
		if _, ok := h[g.AppID]; !ok && g.Perfect() {
			h[g.AppID] = now
			added = true
		}
	}
	if !added {
		return h, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if data, err = json.Marshal(h); err != nil {
		return nil, err
	}
	return h, os.WriteFile(path, data, 0o600)
}
