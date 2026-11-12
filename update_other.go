//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// On Linux, Akron updates itself when it runs as an AppImage: the new AppImage replaces the old one at the same
// path, so shortcuts to it keep working.

func updateFile(version string) string { return "Akron-" + version + "-x86_64.AppImage" }

// installedPath returns the AppImage's path, which its runtime sets, or "" when Akron isn't an AppImage.
func installedPath() string {
	if p := os.Getenv("APPIMAGE"); filepath.IsAbs(p) {
		return p
	}
	return ""
}

// updateDir is next to the AppImage, so the new one can replace it in one rename.
func updateDir(appImage string) string { return filepath.Dir(appImage) }

func applyUpdate(file, appImage string) error {
	if os.Chmod(file, 0o755) != nil || os.Rename(file, appImage) != nil {
		return errors.New("Could not replace the AppImage. Download the new one from the releases page.")
	}
	if exec.Command(appImage).Start() != nil {
		return errors.New("Akron was updated. Open it again to use the new version.")
	}
	return nil
}
