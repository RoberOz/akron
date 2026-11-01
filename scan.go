package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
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

// getUnlockedCount returns how many achievements are unlocked; total is 0 if the game has none.
// It also tells us whether Steam lets us see the game at all (errPrivateGame).
func getUnlockedCount(key, steamID string, appID int) (unlocked, total int, err error) {
	params := url.Values{"key": {key}, "steamid": {steamID}, "appid": {strconv.Itoa(appID)}}
	status, body, err := steamRequest("ISteamUserStats/GetPlayerAchievements/v1", params)
	if err != nil {
		return 0, 0, err
	}
	switch status {
	case http.StatusOK:
	case http.StatusBadRequest: // "Requested app has no stats"
		return 0, 0, nil
	case http.StatusForbidden: // "Profile is not public", returned per game for games marked private
		return 0, 0, errPrivateGame
	default:
		return 0, 0, fmt.Errorf("Unexpected response from Steam (HTTP %d). Try again later.", status)
	}
	var res struct {
		PlayerStats struct {
			Achievements []struct {
				Achieved int `json:"achieved"`
			} `json:"achievements"`
		} `json:"playerstats"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return 0, 0, errors.New("Could not read Steam's response.")
	}
	for _, a := range res.PlayerStats.Achievements {
		unlocked += a.Achieved
	}
	return unlocked, len(res.PlayerStats.Achievements), nil
}

func getUserSets(key, steamID string, appID int) (schemaHash int64, sets []userSet, err error) {
	var res struct {
		Response struct {
			SchemaHash int64     `json:"schema_hash"`
			Groups     []userSet `json:"groups"`
		} `json:"response"`
	}
	params := url.Values{"key": {key}, "steamid": {steamID}, "appid": {strconv.Itoa(appID)}}
	if err := steamGet("IPlayerService/GetUserAchievements/v1", params, &res); err != nil {
		return 0, nil, err
	}
	return res.Response.SchemaHash, res.Response.Groups, nil
}

func getSetSchema(key string, appID int) (gameSchema, error) {
	var res struct {
		Response struct {
			SchemaHash int64       `json:"schema_hash"`
			Groups     []schemaSet `json:"groups"`
		} `json:"response"`
	}
	params := url.Values{"key": {key}, "appid": {strconv.Itoa(appID)}, "language": {"english"}}
	if err := steamGet("IPlayerService/GetGameAchievements/v1", params, &res); err != nil {
		return gameSchema{}, err
	}
	return gameSchema{Hash: res.Response.SchemaHash, Sets: res.Response.Groups}, nil
}

// scanGame decides completion with Steam's own per-set flag. Sets that are archived or have no
// achievements are ignored; sets of unowned DLC are already missing from the user's data.
func scanGame(key, steamID string, g ownedGame, schemas *schemaCache) (GameStats, error) {
	stats := GameStats{AppID: g.AppID, Name: g.Name, Playtime: g.Playtime}
	unlocked, total, err := getUnlockedCount(key, steamID, g.AppID)
	if err != nil || unlocked == 0 {
		// Nothing unlocked means no set can be complete, so the set requests are skipped
		stats.Unlocked, stats.Total = unlocked, total
		return stats, err
	}

	hash, userSets, err := getUserSets(key, steamID, g.AppID)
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
	for _, s := range userSets {
		n, ok := needed[s.ID]
		if !ok {
			continue
		}
		stats.Sets++
		stats.Unlocked += s.Done
		stats.Total += n
		if s.Completed {
			stats.SetsCompleted++
		}
	}
	stats.Completed = stats.Sets > 0 && stats.SetsCompleted == stats.Sets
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
