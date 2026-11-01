package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	cacheTTL = 24 * time.Hour
	// Bump when GameStats changes meaning, so older caches are rescanned instead of misread
	cacheVersion = 5
)

// scanCache is the last library scan of one profile. It holds only public Steam data, never the API key.
type scanCache struct {
	Version      int         `json:"version"`
	FetchedAt    time.Time   `json:"fetched_at"`
	Games        []GameStats `json:"games"`
	PrivateGames int         `json:"private_games"`
}

// cacheFile returns %LocalAppData%\akron\<name> on Windows, ~/.cache/akron/<name> on Linux.
// name must not come from untrusted input without validation, since it becomes part of the path.
func cacheFile(name string) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "akron", name), nil
}

func readJSON(name string, v any) error {
	path, err := cacheFile(name)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func writeJSON(name string, v any) error {
	path, err := cacheFile(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// loadCache returns false if there is no usable cache: missing, unreadable, from an older version, or older than cacheTTL.
// steamID must already be validated.
func loadCache(steamID string) (scanCache, bool) {
	var c scanCache
	if readJSON(steamID+".json", &c) != nil || c.Version != cacheVersion {
		return c, false
	}
	return c, time.Since(c.FetchedAt) < cacheTTL
}

func saveCache(steamID string, c scanCache) error {
	c.Version = cacheVersion
	return writeJSON(steamID+".json", c)
}

// deleteCache removes the scan cache of one profile; it's not an error if there is none.
// The set schema cache is kept, since Steam's schema hash already tells us when it's stale.
func deleteCache(steamID string) error {
	path, err := cacheFile(steamID + ".json")
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// schemaSet is one achievement set of a game, as defined by the developer.
type schemaSet struct {
	ID       int  `json:"groupid"`
	Archived bool `json:"archived"`
	Needed   int  `json:"completion_achievements"`
}

// schemaAchievement is what we keep per achievement: its key, set, icon file name, progress target and hidden state.
type schemaAchievement struct {
	Key         int    `json:"key"`
	Set         int    `json:"set"`
	Archived    bool   `json:"archived,omitempty"`
	Icon        string `json:"icon"`
	MaxProgress int    `json:"max_progress,omitempty"`
	Hidden      bool   `json:"hidden,omitempty"`
	// Only kept for hidden achievements, whose description the player API leaves empty
	HiddenDescription string `json:"hidden_description,omitempty"`
}

// Bump when gameSchema gains fields, so older entries are fetched again once
const schemaVersion = 3

type gameSchema struct {
	Version      int                          `json:"version"`
	Hash         int64                        `json:"hash"`
	Sets         []schemaSet                  `json:"sets"`
	Achievements map[string]schemaAchievement `json:"achievements"` // by API name
}

// schemaCache keeps each game's set schema until Steam reports a different schema hash.
// It has no expiry, because the hash tells us when it's out of date.
type schemaCache struct {
	mu    sync.Mutex
	Games map[int]gameSchema
}

const schemaCacheFile = "schemas.json"

func loadSchemaCache() *schemaCache {
	c := &schemaCache{Games: map[int]gameSchema{}}
	if readJSON(schemaCacheFile, &c.Games) != nil || c.Games == nil {
		c.Games = map[int]gameSchema{}
	}
	return c
}

func (c *schemaCache) get(appID int, hash int64) (gameSchema, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.Games[appID]
	return s, ok && s.Hash == hash && s.Version == schemaVersion
}

func (c *schemaCache) put(appID int, s gameSchema) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Games[appID] = s
}

func (c *schemaCache) save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return writeJSON(schemaCacheFile, c.Games)
}
