package main

import (
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func openWorkspaceFile(path string) error {
	// The Windows shell runs executables and shortcuts when asked to open them.
	switch strings.ToLower(filepath.Ext(strings.TrimRight(path, " ."))) {
	case "", ".exe", ".com", ".bat", ".cmd", ".ps1", ".msi", ".scr", ".pif",
		".lnk", ".url", ".website", ".hta", ".application", ".appref-ms",
		".cpl", ".msc", ".reg", ".inf", ".vbs", ".vbe", ".js", ".jse",
		".wsf", ".wsh", ".scf", ".sct":
		return errors.New("this file type cannot be opened from chat")
	}
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, file, nil, nil, 1)
}
