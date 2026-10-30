package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

var apiKeyPattern = regexp.MustCompile(`^[0-9A-Fa-f]{32}$`)

var httpClient = &http.Client{Timeout: 15 * time.Second}

// checkAPIKey validates the key format, then asks Steam whether it accepts the key.
// Steam answers 403 for an invalid key.
func checkAPIKey(key string) error {
	if !apiKeyPattern.MatchString(key) {
		return errors.New("The key must be 32 hexadecimal characters.")
	}
	q := url.Values{"key": {key}, "vanityurl": {"gaben"}}
	resp, err := httpClient.Get("https://api.steampowered.com/ISteamUser/ResolveVanityURL/v1/?" + q.Encode())
	if err != nil {
		return errors.New("Could not reach Steam. Check your internet connection.")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusForbidden:
		return errors.New("Steam rejected this key.")
	default:
		return fmt.Errorf("Unexpected response from Steam (HTTP %d). Try again later.", resp.StatusCode)
	}
}
