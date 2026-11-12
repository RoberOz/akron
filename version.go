package main

import (
	_ "embed"
	"encoding/json"
)

// wails.json holds the version (info.productVersion), so it's set in one place for the app and the Windows exe
//
//go:embed wails.json
var wailsJSON []byte

// GetVersion returns the app version, e.g. "0.4.1".
func (a *App) GetVersion() string {
	var cfg struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	_ = json.Unmarshal(wailsJSON, &cfg) // wails.json is part of the build, so it's always valid
	return cfg.Info.ProductVersion
}
