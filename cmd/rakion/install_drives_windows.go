package main

import "syscall"

const hasInstallDrives = true

func installDrives() []string {
	mask, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetLogicalDrives").Call()
	var dirs []string
	for i := 0; i < 26; i++ {
		if mask&(1<<i) != 0 {
			dirs = append(dirs, string(rune('A'+i))+`:\`)
		}
	}
	return dirs
}
