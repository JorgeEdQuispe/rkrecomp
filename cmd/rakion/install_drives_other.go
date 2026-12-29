//go:build !windows

package main

const hasInstallDrives = false

func installDrives() []string { return nil }
