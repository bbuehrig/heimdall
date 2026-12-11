package osopen

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Result describes a desktop launch attempt.
type Result struct {
	Path    string `json:"path"`
	App     string `json:"app,omitempty"`
	Warning string `json:"warning,omitempty"`
}

// Open launches path with a suitable desktop application so Save can write back
// to the same filesystem path when the app supports in-place editing.
//
// macOS: Microsoft Office or LibreOffice for Office formats (in-place); otherwise
// Finder. If only Pages/Numbers/Keynote would handle an Office file, Open returns
// a Warning and does not launch (iWork imports and won't save as .docx/.xlsx).
// Windows: start + MoTW clear. Linux: libreoffice/soffice when present, else xdg-open.
func Open(path string) (Result, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return Result{}, err
	}
	if _, err := os.Stat(abs); err != nil {
		return Result{Path: abs}, err
	}
	ClearOriginFlags(abs)

	name, args, app, warning, err := openCommand(runtime.GOOS, abs)
	res := Result{Path: abs, App: app, Warning: warning}
	if err != nil {
		return res, err
	}
	if name == "" {
		// Soft-block: no suitable in-place editor (iWork-only Office case).
		return res, nil
	}
	if err := runDesktop(name, args...); err != nil {
		return res, err
	}
	return res, nil
}

func openCommand(goos, abs string) (name string, args []string, app string, warning string, err error) {
	switch goos {
	case "darwin":
		if pref, warn := preferredDarwinApp(abs); pref != "" {
			return "open", []string{"-a", pref, "--", abs}, pref, "", nil
		} else if warn != "" {
			// Do not hand Office files to Pages/Numbers — that breaks the path/format.
			return "", nil, "", warn, nil
		}
		return "osascript", []string{
			"-e", "on run argv",
			"-e", "set f to (POSIX file (item 1 of argv)) as alias",
			"-e", "tell application \"Finder\"",
			"-e", "open f",
			"-e", "activate",
			"-e", "end tell",
			"-e", "end run",
			"--",
			abs,
		}, "Finder", "", nil
	case "windows":
		return "cmd", []string{"/c", "start", "", abs}, "", "", nil
	case "linux":
		if bin := linuxLibreOffice(); bin != "" && classifyOffice(abs) != kindOther {
			return bin, []string{abs}, filepath.Base(bin), "", nil
		}
		return "xdg-open", []string{abs}, "xdg-open", "", nil
	default:
		return "", nil, "", "", fmt.Errorf("open not supported on %s", goos)
	}
}
