package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"sync"
	"sync/atomic"
)

const scanWorkers = 8

// GameStats is one game's progress, counted the way Steam's achievement sets count it. Playtime is in minutes.
type GameStats struct {
	AppID         int    `json:"appId"`
	Name          string `json:"name"`
	Playtime      int    `json:"playtime"`
	Unlocked      int    `json:"unlocked"`
	Total         int    `json:"total"`
	SetsCompleted int    `json:"setsCompleted"`
	Sets          int    `json:"sets"`
	Completed     bool   `json:"completed"`
	// PerfectedAt is when the game became 100% (the last unlock in the counted sets, Unix seconds);
	// 0 unless the game is 100% now
	PerfectedAt int64 `json:"perfectedAt,omitempty"`
	// Locked lists the achievements still missing in the counted sets; empty for 100% games
	// and for games with nothing unlocked yet.
	Locked []LockedAchievement `json:"locked,omitempty"`
}

type LockedAchievement struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"` // Steam CDN URL, loaded live and never stored
	// Hidden achievements are shown blank like on Steam until the user chooses to reveal them
	Hidden bool `json:"hidden,omitempty"`
	// For achievements that track progress (e.g. 4 of 10); MaxProgress is 0 for the others
	Progress    int `json:"progress,omitempty"`
	MaxProgress int `json:"maxProgress,omitempty"`
}

// Perfect means 100%: Steam counts the game as completed and no achievements were added since.
// Steam keeps a set completed even when the developer later adds achievements to it.
func (g GameStats) Perfect() bool {
	return g.Completed && g.Unlocked == g.Total
}

type ownedGame struct {
	AppID    int    `json:"appid"`
	Name     string `json:"name"`
	Playtime int    `json:"playtime_forever"`
	HasStats bool   `json:"has_community_visible_stats"`
}

// userSet is the user's progress on one achievement set. Steam leaves out sets of DLC the user doesn't own.
type userSet struct {
	ID        int  `json:"groupid"`
	Done      int  `json:"completed_achievements"`
	Completed bool `json:"is_completed"`
}

func getOwnedGames(key, steamID string) ([]ownedGame, error) {
	var res struct {
		Response struct {
			Games *[]ownedGame `json:"games"`
		} `json:"response"`
	}
	params := url.Values{
		"key": {key}, "steamid": {steamID},
		"include_appinfo": {"1"}, "include_played_free_games": {"1"},
		// Without these two, free games like "Unlock The King" are missing
		"include_free_sub": {"1"}, "skip_unvetted_apps": {"0"},
	}
	if err := steamGet("IPlayerService/GetOwnedGames/v1", params, &res); err != nil {
		return nil, err
	}
	if res.Response.Games == nil {
		return nil, errors.New(`Could not get your game list. Your Steam profile and its "Game details" must be public.`)
	}
	return *res.Response.Games, nil
}

// errPrivateGame means Steam hides this game's achievements, e.g. the game is marked private in the library.
var errPrivateGame = errors.New("private game")

// playerAchievement is one achievement as the player sees it. Steam leaves the description empty
// for hidden achievements that are still locked, so we don't spoil them either.
type playerAchievement struct {
	APIName     string `json:"apiname"`
	Achieved    int    `json:"achieved"`
	UnlockTime  int64  `json:"unlocktime"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// getPlayerAchievements returns all of a game's achievements (none if the game has no stats).
// It also tells us whether Steam lets us see the game at all (errPrivateGame).
func getPlayerAchievements(key, steamID string, appID int) ([]playerAchievement, error) {
	params := url.Values{"key": {key}, "steamid": {steamID}, "appid": {strconv.Itoa(appID)}, "l": {"english"}}
	status, body, err := steamRequest("ISteamUserStats/GetPlayerAchievements/v1", params)
	if err != nil {
		return nil, err
	}
	switch status {
	case http.StatusOK:
	case http.StatusBadRequest: // "Requested app has no stats"
		return nil, nil
	case http.StatusForbidden: // "Profile is not public", returned per game for games marked private
		return nil, errPrivateGame
	default:
		return nil, fmt.Errorf("Unexpected response from Steam (HTTP %d). Try again later.", status)
	}
	var res struct {
		PlayerStats struct {
			Achievements []playerAchievement `json:"achievements"`
		} `json:"playerstats"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("Could not read Steam's response.")
	}
	return res.PlayerStats.Achievements, nil
}

// getUserSets returns the user's set progress and, by achievement key, the progress of locked
// achievements that track one (e.g. 4 of 10). Steam leaves out achievements with no progress yet.
func getUserSets(key, steamID string, appID int) (schemaHash int64, sets []userSet, progress map[int]int, err error) {
	var res struct {
		Response struct {
			SchemaHash   int64     `json:"schema_hash"`
			Groups       []userSet `json:"groups"`
			Achievements []struct {
				Key      int  `json:"internal_key"`
				Progress *int `json:"progress_int"`
			} `json:"achievements"`
		} `json:"response"`
	}
	params := url.Values{"key": {key}, "steamid": {steamID}, "appid": {strconv.Itoa(appID)}}
	if err := steamGet("IPlayerService/GetUserAchievements/v1", params, &res); err != nil {
		return 0, nil, nil, err
	}
	progress = map[int]int{}
	for _, a := range res.Response.Achievements {
		if a.Progress != nil {
			progress[a.Key] = *a.Progress
		}
	}
	return res.Response.SchemaHash, res.Response.Groups, progress, nil
}

func getSetSchema(key string, appID int) (gameSchema, error) {
	var res struct {
		Response struct {
			SchemaHash   int64       `json:"schema_hash"`
			Groups       []schemaSet `json:"groups"`
			Achievements []struct {
				APIName      string `json:"internal_name"`
				Key          int    `json:"internal_key"`
				Set          int    `json:"groupid"`
				Archived     bool   `json:"archived"`
				Icon         string `json:"icon"`
				ProgressType int    `json:"progress_type"`
				MaxProgress  int    `json:"max_progress_int"`
				Hidden       bool   `json:"hidden"`
				Description  string `json:"localized_desc"`
			} `json:"achievements"`
		} `json:"response"`
	}
	params := url.Values{"key": {key}, "appid": {strconv.Itoa(appID)}, "language": {"english"}}
	if err := steamGet("IPlayerService/GetGameAchievements/v1", params, &res); err != nil {
		return gameSchema{}, err
	}
	s := gameSchema{
		Version:      schemaVersion,
		Hash:         res.Response.SchemaHash,
		Sets:         res.Response.Groups,
		Achievements: map[string]schemaAchievement{},
	}
	for _, a := range res.Response.Achievements {
		sa := schemaAchievement{Key: a.Key, Set: a.Set, Archived: a.Archived, Icon: a.Icon}
		if a.ProgressType != 0 {
			sa.MaxProgress = a.MaxProgress
		}
		if a.Hidden {
			// The player API blanks hidden descriptions; keep it so the user can reveal it on click
			sa.Hidden, sa.HiddenDescription = true, a.Description
		}
		s.Achievements[a.APIName] = sa
	}
	return s, nil
}

// iconFilePattern guards the icon URL we build from Steam's data.
var iconFilePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+\.(jpg|png)$`)

func iconURL(appID int, file string) string {
	if !iconFilePattern.MatchString(file) {
		return ""
	}
	return fmt.Sprintf("https://cdn.akamai.steamstatic.com/steamcommunity/public/images/apps/%d/%s", appID, file)
}

// scanGame decides completion with Steam's own per-set flag. Sets that are archived or have no
// achievements are ignored; sets of unowned DLC are already missing from the user's data.
func scanGame(key, steamID string, g ownedGame, schemas *schemaCache) (GameStats, error) {
	stats := GameStats{AppID: g.AppID, Name: g.Name, Playtime: g.Playtime}
	achievements, err := getPlayerAchievements(key, steamID, g.AppID)
	if err != nil {
		return stats, err
	}
	stats.Total = len(achievements)
	for _, a := range achievements {
		stats.Unlocked += a.Achieved
	}
	if stats.Unlocked == 0 {
		// Nothing unlocked means no set can be complete, so the set requests are skipped
		return stats, nil
	}
	stats.Unlocked, stats.Total = 0, 0

	hash, userSets, progress, err := getUserSets(key, steamID, g.AppID)
	if err != nil {
		return stats, err
	}
	schema, ok := schemas.get(g.AppID, hash)
	if !ok {
		if schema, err = getSetSchema(key, g.AppID); err != nil {
			return stats, err
		}
		schemas.put(g.AppID, schema)
	}
	needed := map[int]int{}
	for _, s := range schema.Sets {
		if !s.Archived && s.Needed > 0 {
			needed[s.ID] = s.Needed
		}
	}
	ownedSets := map[int]bool{}
	for _, s := range userSets {
		n, ok := needed[s.ID]
		if !ok {
			continue
		}
		ownedSets[s.ID] = true
		stats.Sets++
		stats.Unlocked += s.Done
		stats.Total += n
		if s.Completed {
			stats.SetsCompleted++
		}
	}
	stats.Completed = stats.Sets > 0 && stats.SetsCompleted == stats.Sets
	perfect := stats.Perfect()

	// For a 100% game, note its last unlock; otherwise keep what's still locked, so the app can show
	// either without more requests. Only achievements in the counted sets matter.
	for _, a := range achievements {
		s, ok := schema.Achievements[a.APIName]
		if !ok || s.Archived {
			continue
		}
		if _, counted := needed[s.Set]; !counted || !ownedSets[s.Set] {
			continue
		}
		if perfect {
			stats.PerfectedAt = max(stats.PerfectedAt, a.UnlockTime)
			continue
		}
		if a.Achieved == 1 {
			continue
		}
		description := a.Description
		if s.Hidden && description == "" {
			description = s.HiddenDescription
		}
		stats.Locked = append(stats.Locked, LockedAchievement{
			Name: a.Name, Description: description, Icon: iconURL(g.AppID, s.Icon), Hidden: s.Hidden,
			Progress: progress[s.Key], MaxProgress: s.MaxProgress,
		})
	}
	return stats, nil
}

// scanLibrary fetches progress for every owned game that has achievements, scanWorkers games at a time.
// Requests: 1 + K (K = games with achievements) + 1 per game with something unlocked
// + 1 per game whose set schema isn't cached yet. Games Steam keeps private are left out and only counted.
func scanLibrary(key, steamID string, progress func(done, total int)) (stats []GameStats, privateGames int, err error) {
	owned, err := getOwnedGames(key, steamID)
	if err != nil {
		return nil, 0, err
	}
	var games []ownedGame
	for _, g := range owned {
		if g.HasStats {
			games = append(games, g)
		}
	}
	schemas := loadSchemaCache()

	results := make([]GameStats, len(games))
	errs := make([]error, len(games))
	var done atomic.Int32
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range scanWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i], errs[i] = scanGame(key, steamID, games[i], schemas)
				progress(int(done.Add(1)), len(games))
			}
		}()
	}
	for i := range games {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	// The schema cache only saves requests; a failed save shouldn't fail the scan
	_ = schemas.save()

	stats = []GameStats{}
	for i, r := range results {
		switch {
		case errors.Is(errs[i], errPrivateGame):
			privateGames++
		case errs[i] != nil:
			return nil, 0, errs[i]
		case r.Total > 0:
			stats = append(stats, r)
		}
	}
	return stats, privateGames, nil
}
