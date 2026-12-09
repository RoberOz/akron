package main

import (
	"errors"
	"regexp"
	"slices"
)

// DateSettings is how dates and numbers are shown. Empty fields mean "detected from the system";
// Locale is the system's date/time locale, used for those defaults.
type DateSettings struct {
	TimeZone     string `json:"timeZone"`
	DateFormat   string `json:"dateFormat"`
	TimeFormat   string `json:"timeFormat"`
	NumberFormat string `json:"numberFormat"`
	Locale       string `json:"locale"`
}

var (
	timeZonePattern = regexp.MustCompile(`^[A-Za-z]+(/[A-Za-z0-9_+-]+){0,2}$`)
	localePattern   = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)
)

func (a *App) GetDateSettings() (DateSettings, error) {
	cfg, err := loadConfig()
	if err != nil {
		return DateSettings{}, err
	}
	s := DateSettings{TimeZone: cfg.TimeZone, DateFormat: cfg.DateFormat, TimeFormat: cfg.TimeFormat, NumberFormat: cfg.NumberFormat}
	// The frontend passes it to Intl, which rejects malformed tags
	if l := systemTimeLocale(); localePattern.MatchString(l) {
		s.Locale = l
	}
	return s, nil
}

func (a *App) SaveDateSettings(s DateSettings) error {
	if s.TimeZone != "" && (len(s.TimeZone) > 64 || !timeZonePattern.MatchString(s.TimeZone)) {
		return errors.New("Invalid time zone.")
	}
	if !slices.Contains([]string{"", "dmy", "mdy", "ymd"}, s.DateFormat) {
		return errors.New("Invalid date format.")
	}
	if !slices.Contains([]string{"", "24", "12"}, s.TimeFormat) {
		return errors.New("Invalid time format.")
	}
	if !slices.Contains([]string{"", "comma", "dot", "space"}, s.NumberFormat) {
		return errors.New("Invalid number format.")
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.TimeZone, cfg.DateFormat, cfg.TimeFormat, cfg.NumberFormat = s.TimeZone, s.DateFormat, s.TimeFormat, s.NumberFormat
	return saveConfig(cfg)
}
