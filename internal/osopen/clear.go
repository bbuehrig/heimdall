package osopen

import (
	"os"
	"os/exec"
	"runtime"
)

// ClearOriginFlags removes download/quarantine markers that make Office and
// other editors open a temporary copy instead of the original working path.
// Safe to call when attributes are absent. Works on Linux (no-op), Windows (MoTW),
// and macOS (quarantine / where-from / macl), including package bundles.
func ClearOriginFlags(path string) {
	switch runtime.GOOS {
	case "darwin":
		clearDarwinXattrs(path)
	case "windows":
		// Mark-of-the-Web alternate data stream → Protected View / copy semantics.
		_ = os.Remove(path + ":Zone.Identifier")
	}
}

func clearDarwinXattrs(path string) {
	for _, name := range []string{
		"com.apple.quarantine",
		"com.apple.macl",
		"com.apple.metadata:kMDItemWhereFroms",
	} {
		// -r: iWork/Office packages are directories; ignore if attr missing.
		_ = exec.Command("xattr", "-dr", name, path).Run()
	}
}
