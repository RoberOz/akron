package main

import (
	"encoding/json"
	"errors"
)

// appError is an error shown to the user; the frontend translates it by its code.
type appError struct {
	Code   string         `json:"code"`
	Params map[string]int `json:"params,omitempty"`
}

func (e *appError) Error() string { return e.Code }

// formatError is the Wails ErrorFormatter. It returns JSON text, because the Wails v2 runtime rejects
// with new Error(value), which turns an object into "[object Object]". Other errors become "unknown",
// since they may contain file paths or URLs.
func formatError(err error) any {
	var e *appError
	if !errors.As(err, &e) {
		e = &appError{Code: "unknown"}
	}
	data, _ := json.Marshal(e) // can't fail: only strings and ints
	return string(data)
}
