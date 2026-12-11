package osopen

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Reveal opens the system file manager and selects path (Finder, Explorer, …).
// Requires a desktop session on the machine running Heimdall (not useful in headless Docker).
func Reveal(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Stat(abs); err != nil {
		return err
	}
	name, args, err := revealCommand(runtime.GOOS, abs)
	if err != nil {
		return err
	}
	return runDesktop(name, args...)
}

func revealCommand(goos, abs string) (name string, args []string, err error) {
	switch goos {
	case "darwin":
		return "open", []string{"-R", abs}, nil
	case "windows":
		// explorer treats "/select," + path as one argument (comma, no space).
		return "explorer", []string{"/select," + abs}, nil
	case "linux":
		return "dbus-send", linuxShowItemsArgs(abs), nil
	default:
		return "", nil, fmt.Errorf("reveal not supported on %s", goos)
	}
}

func linuxShowItemsArgs(abs string) []string {
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	return []string{
		"--session",
		"--dest=org.freedesktop.FileManager1",
		"--type=method_call",
		"/org/freedesktop/FileManager1",
		"org.freedesktop.FileManager1.ShowItems",
		"array:string:" + u.String(),
		"string:",
	}
}

// RevealOrOpenDir tries Reveal; on Linux falls back to opening the parent folder.
func RevealOrOpenDir(path string) error {
	err := Reveal(path)
	if err == nil || runtime.GOOS != "linux" {
		return err
	}
	abs, aerr := filepath.Abs(path)
	if aerr != nil {
		return err
	}
	dir := filepath.Dir(abs)
	if oerr := exec.Command("xdg-open", dir).Run(); oerr != nil {
		return fmt.Errorf("reveal failed (%v); xdg-open: %w", err, oerr)
	}
	return nil
}
