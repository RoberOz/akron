//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func updateFile(version string) string { return "Akron-" + version + "-x86_64-setup.exe" }

// installedPath returns Akron's folder when the installer put it there (with uninstall.exe next to it), else "".
func installedPath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(dir, "uninstall.exe")); err != nil {
		return ""
	}
	return dir
}

func updateDir(string) string { return os.TempDir() }

// applyUpdate runs the installer silently into the same folder. Windows asks for admin rights, and the installer
// starts Akron again when it's done (/relaunch, see build/windows/installer/project.nsi).
func applyUpdate(setup, dir string) error {
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(setup)
	args, _ := windows.UTF16PtrFromString("/S /relaunch /D=" + dir) // /D= must come last and unquoted
	if windows.ShellExecute(0, verb, file, args, nil, windows.SW_SHOWNORMAL) != nil {
		return errors.New("The update was cancelled.")
	}
	return nil
}
