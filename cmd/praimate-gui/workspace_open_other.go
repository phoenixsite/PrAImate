//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func openWorkspaceFile(path string) error {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".desktop", ".command":
		return errors.New("this file type cannot be opened from chat")
	}
	if runtime.GOOS == "darwin" {
		return exec.Command("open", path).Run()
	}
	return exec.Command("xdg-open", path).Run()
}
