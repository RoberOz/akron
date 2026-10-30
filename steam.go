package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	apiKeyPattern     = regexp.MustCompile(`^[0-9A-Fa-f]{32}$`)
	steamIDPattern    = regexp.MustCompile(`^7656119\d{10}$`)
	vanityPattern     = regexp.MustCompile(`^[A-Za-z0-9_-]{2,32}$`)
	profileURLPattern = regexp.MustCompile(`^(?:https?://)?(?:www\.)?steamcommunity\.com/(id|profiles)/([^/?#]+)/?(?:[?#].*)?$`)
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

type Profile struct {
	SteamID   string `json:"steamId"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl"`
}

// steamGet calls a Steam Web API method and decodes the JSON response into out (if not nil).
// Errors never include the request URL, because it contains the API key.
func steamGet(method string, params url.Values, out any) error {
	resp, err := httpClient.Get("https://api.steampowered.com/" + method + "/?" + params.Encode())
	if err != nil {
		return errors.New("Could not reach Steam. Check your internet connection.")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden:
		return errors.New("Steam rejected the API key.")
	case http.StatusTooManyRequests:
		return errors.New("Steam is limiting requests. Try again in a minute.")
	default:
		return fmt.Errorf("Unexpected response from Steam (HTTP %d). Try again later.", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return errors.New("Could not read Steam's response.")
	}
	return nil
}

// checkAPIKey validates the key format, then asks Steam whether it accepts the key.
func checkAPIKey(key string) error {
	if !apiKeyPattern.MatchString(key) {
		return errors.New("The key must be 32 hexadecimal characters.")
	}
	return steamGet("ISteamUser/ResolveVanityURL/v1", url.Values{"key": {key}, "vanityurl": {"gaben"}}, nil)
}

// resolveSteamID turns a SteamID64 or a profile URL (/profiles/<id> or /id/<custom-url>) into a SteamID64.
func resolveSteamID(key, input string) (string, error) {
	input = strings.TrimSpace(input)
	if steamIDPattern.MatchString(input) {
		return input, nil
	}
	m := profileURLPattern.FindStringSubmatch(input)
	if m == nil {
		return "", errors.New("Enter your SteamID64 or profile link.")
	}
	if m[1] == "profiles" {
		if !steamIDPattern.MatchString(m[2]) {
			return "", errors.New("This profile link doesn't contain a valid SteamID64.")
		}
		return m[2], nil
	}
	vanity := m[2]
	if !vanityPattern.MatchString(vanity) {
		return "", errors.New("This profile link isn't valid.")
	}

	var res struct {
		Response struct {
			SteamID string `json:"steamid"`
			Success int    `json:"success"`
		} `json:"response"`
	}
	if err := steamGet("ISteamUser/ResolveVanityURL/v1", url.Values{"key": {key}, "vanityurl": {vanity}}, &res); err != nil {
		return "", err
	}
	if res.Response.Success != 1 || !steamIDPattern.MatchString(res.Response.SteamID) {
		return "", errors.New("No Steam profile found for this link.")
	}
	return res.Response.SteamID, nil
}

func getProfile(key, steamID string) (Profile, error) {
	var res struct {
		Response struct {
			Players []struct {
				PersonaName string `json:"personaname"`
				AvatarFull  string `json:"avatarfull"`
			} `json:"players"`
		} `json:"response"`
	}
	if err := steamGet("ISteamUser/GetPlayerSummaries/v2", url.Values{"key": {key}, "steamids": {steamID}}, &res); err != nil {
		return Profile{}, err
	}
	if len(res.Response.Players) == 0 {
		return Profile{}, errors.New("No Steam profile found with this ID.")
	}
	p := res.Response.Players[0]
	avatar := p.AvatarFull
	if !strings.HasPrefix(avatar, "https://") {
		avatar = ""
	}
	return Profile{SteamID: steamID, Name: p.PersonaName, AvatarURL: avatar}, nil
}
