package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Updates come from the GitHub releases, which the release workflow builds (.github/workflows/release.yml)
const (
	latestReleaseURL = "https://api.github.com/repos/RoberOz/akron/releases/latest"
	releasesPage     = "https://github.com/RoberOz/akron/releases/latest"
	downloadPrefix   = "https://github.com/RoberOz/akron/releases/download/"
)

var (
	versionPattern = regexp.MustCompile(`^\d{1,4}\.\d{1,4}\.\d{1,4}$`)
	downloadClient = &http.Client{Timeout: 10 * time.Minute}
)

// latestRelease returns the newest release's version (e.g. "0.5.1") and its download links by file name.
func latestRelease() (string, map[string]string, error) {
	resp, err := httpClient.Get(latestReleaseURL)
	if err != nil {
		return "", nil, errors.New("Could not reach GitHub to check for updates.")
	}
	defer resp.Body.Close()
	var release struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release) != nil {
		return "", nil, errors.New("Could not check for updates.")
	}
	version := strings.TrimPrefix(release.Tag, "v")
	if !versionPattern.MatchString(version) {
		return "", nil, errors.New("Could not check for updates.")
	}
	links := map[string]string{}
	for _, a := range release.Assets {
		if strings.HasPrefix(a.URL, downloadPrefix) {
			links[a.Name] = a.URL
		}
	}
	return version, links, nil
}

// newer reports whether version a is higher than b (both like "0.5.1").
func newer(a, b string) bool {
	var x, y [3]int
	fmt.Sscanf(a, "%d.%d.%d", &x[0], &x[1], &x[2])
	fmt.Sscanf(b, "%d.%d.%d", &y[0], &y[1], &y[2])
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// CheckUpdate returns the newer version that's ready to download, or "" when Akron is up to date.
func (a *App) CheckUpdate() string {
	version, links, err := latestRelease()
	if err != nil || !newer(version, a.GetVersion()) || links[updateFile(version)] == "" || links["SHA256SUMS"] == "" {
		return ""
	}
	return version
}

// InstallUpdate downloads the newest release, checks it against its SHA256SUMS, installs it and restarts Akron.
// When Akron doesn't run from the installer or the AppImage (e.g. a dev build), it opens the download page instead.
func (a *App) InstallUpdate() error {
	target := installedPath()
	if target == "" {
		runtime.BrowserOpenURL(a.ctx, releasesPage)
		return nil
	}
	version, links, err := latestRelease()
	if err != nil {
		return err
	}
	name := updateFile(version)
	sum, err := expectedSum(links["SHA256SUMS"], name)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(updateDir(target), ".akron-update-*-"+name)
	if err != nil {
		return errors.New("Could not save the update.")
	}
	if err = download(links[name], file, sum); err == nil {
		err = applyUpdate(file.Name(), target)
	}
	if err != nil {
		os.Remove(file.Name())
		return err
	}
	runtime.Quit(a.ctx)
	return nil
}

// expectedSum reads the SHA-256 of file name from the release's SHA256SUMS ("<hex>  <name>" lines).
func expectedSum(url, name string) (string, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return "", errors.New("Could not download the update.")
	}
	defer resp.Body.Close()
	lines := bufio.NewScanner(io.LimitReader(resp.Body, 64<<10))
	for lines.Scan() {
		if sum, file, ok := strings.Cut(lines.Text(), "  "); ok && file == name && len(sum) == 64 {
			return sum, nil
		}
	}
	return "", errors.New("Could not download the update.")
}

// download saves url to file and fails unless its SHA-256 is sum.
func download(url string, file *os.File, sum string) error {
	defer file.Close()
	resp, err := downloadClient.Get(url)
	if err != nil || resp.StatusCode != http.StatusOK {
		if err == nil {
			resp.Body.Close()
		}
		return errors.New("Could not download the update.")
	}
	defer resp.Body.Close()
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, 500<<20)); err != nil {
		return errors.New("Could not download the update.")
	}
	if hex.EncodeToString(hash.Sum(nil)) != strings.ToLower(sum) {
		return errors.New("The downloaded update is damaged. Try again.")
	}
	return file.Close()
}
