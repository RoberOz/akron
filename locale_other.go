//go:build !windows

package main

import (
	"os"
	"strings"
)

// systemTimeLocale returns the locale used for dates and times, e.g. "tr-TR" from LC_TIME=tr_TR.UTF-8.
// It can differ from the UI language (LANG), which is what the webview reports.
func systemTimeLocale() string {
	for _, name := range []string{"LC_ALL", "LC_TIME", "LANG"} {
		v := os.Getenv(name)
		if v == "" {
			continue
		}
		v, _, _ = strings.Cut(v, ".") // drop the encoding, e.g. ".UTF-8"
		v, _, _ = strings.Cut(v, "@") // and any modifier
		if v == "C" || v == "POSIX" {
			return ""
		}
		return strings.ReplaceAll(v, "_", "-")
	}
	return ""
}
