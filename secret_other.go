//go:build !windows

package main

// Outside Windows the key is stored as plain text; the config file is readable only by its owner (0600).
func protectSecret(s string) (string, error) { return s, nil }

func unprotectSecret(s string) (string, error) { return s, nil }
