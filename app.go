package main

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App holds the methods exposed to the frontend.
type App struct {
	ctx context.Context // needed to send scan progress events to the frontend
	// Serializes GetLibrary: a page opened mid-scan waits for it, then reads the fresh cache instead of rescanning
	libraryMu sync.Mutex
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type SetupStatus struct {
	HasAPIKey  bool `json:"hasApiKey"`
	HasProfile bool `json:"hasProfile"`
	HideInfo   bool `json:"hideInfo"`
}

// GetSetupStatus reports which setup steps are done. The key itself is never sent to the frontend.
func (a *App) GetSetupStatus() (SetupStatus, error) {
	cfg, err := loadConfig()
	if err != nil {
		return SetupStatus{}, err
	}
	return SetupStatus{HasAPIKey: cfg.SteamAPIKey != "", HasProfile: cfg.SteamID != "", HideInfo: cfg.HideInfo}, nil
}

// SetHideInfo saves whether the profile name, avatar and IDs are masked on screen.
func (a *App) SetHideInfo(hide bool) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.HideInfo = hide
	return saveConfig(cfg)
}

// GetLanguage returns the saved UI language; empty means English.
func (a *App) GetLanguage() (string, error) {
	cfg, err := loadConfig()
	return cfg.Language, err
}

func (a *App) SaveLanguage(lang string) error {
	if !slices.Contains([]string{"", "en", "tr", "de", "fr", "es", "ru", "it", "uk"}, lang) {
		return &appError{Code: "invalidLanguage"}
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.Language = lang
	return saveConfig(cfg)
}

func (a *App) SaveAPIKey(key string) error {
	key = strings.TrimSpace(key)
	// Don't ask Steam to check the key that's already saved
	if saved, err := loadAPIKey(); err == nil && saved == key {
		return &appError{Code: "apiKeyAlreadySaved"}
	}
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

// GetSavedProfile returns the saved profile's name and avatar for the settings page.
func (a *App) GetSavedProfile() (Profile, error) {
	steamID, err := savedSteamID()
	if err != nil {
		return Profile{}, err
	}
	key, err := loadAPIKey()
	if err != nil {
		return Profile{}, err
	}
	return getProfile(key, steamID)
}

func (a *App) SaveProfile(steamID string) error {
	if !steamIDPattern.MatchString(steamID) {
		return &appError{Code: "invalidSteamId"}
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.SteamID = steamID
	return saveConfig(cfg)
}

type Library struct {
	FetchedAt     int64       `json:"fetchedAt"` // Unix seconds
	Games         []GameStats `json:"games"`
	PrivateGames  int         `json:"privateGames"`
	PerfectBefore []int       `json:"perfectBefore"` // appids that were 100% at some point
	Hidden        hiddenGames `json:"hidden"`        // games the user hid from the lists, appid → Unix time
}

// savedSteamID returns the saved profile's SteamID64, validated, since it is used in cache file names.
func savedSteamID() (string, error) {
	cfg, err := loadConfig()
	if err != nil {
		return "", err
	}
	if !steamIDPattern.MatchString(cfg.SteamID) {
		return "", &appError{Code: "noProfileSaved"}
	}
	return cfg.SteamID, nil
}

// ClearCache deletes the saved scan, so the next GetLibrary call rescans the library.
func (a *App) ClearCache() error {
	steamID, err := savedSteamID()
	if err != nil {
		return err
	}
	return deleteCache(steamID)
}

// GetLibrary returns every game with achievements and its progress; each page filters what it shows.
// The library is scanned only when the 1-day cache is missing or expired.
func (a *App) GetLibrary() (Library, error) {
	a.libraryMu.Lock()
	defer a.libraryMu.Unlock()
	steamID, err := savedSteamID()
	if err != nil {
		return Library{}, err
	}
	cache, ok := loadCache(steamID)
	if !ok {
		key, err := loadAPIKey()
		if err != nil {
			return Library{}, err
		}
		games, privateGames, err := scanLibrary(key, steamID, func(done, total int) {
			runtime.EventsEmit(a.ctx, "scan:progress", done, total)
		})
		if err != nil {
			return Library{}, err
		}
		cache = scanCache{FetchedAt: time.Now(), Games: games, PrivateGames: privateGames}
		if err := saveCache(steamID, cache); err != nil {
			return Library{}, err
		}
	}
	history, err := recordPerfect(steamID, cache.Games)
	if err != nil {
		return Library{}, err
	}
	perfectBefore := []int{}
	for appID := range history {
		perfectBefore = append(perfectBefore, appID)
	}
	hidden, err := loadHidden(steamID)
	if err != nil {
		return Library{}, err
	}
	return Library{
		FetchedAt:     cache.FetchedAt.Unix(),
		Games:         cache.Games,
		PrivateGames:  cache.PrivateGames,
		PerfectBefore: perfectBefore,
		Hidden:        hidden,
	}, nil
}

// SetHidden hides a game from the lists, or shows it again.
func (a *App) SetHidden(appID int, hide bool) error {
	steamID, err := savedSteamID()
	if err != nil {
		return err
	}
	return setHidden(steamID, appID, hide)
}

func loadAPIKey() (string, error) {
	cfg, err := loadConfig()
	if err != nil {
		return "", err
	}
	if cfg.SteamAPIKey == "" {
		return "", &appError{Code: "noApiKeySaved"}
	}
	key, err := unprotectSecret(cfg.SteamAPIKey)
	if err != nil {
		return "", &appError{Code: "apiKeyDecryptFailed"}
	}
	return key, nil
}
