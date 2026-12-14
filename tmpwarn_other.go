//go:build !linux

package main

// tmpWarning is Linux-only: elsewhere /tmp isn't checked.
func tmpWarning(string) string { return "" }
