package dirs

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// UserDataDir returns ~/.local/share on Linux, ~/Library/Application Support on macOS,
// and %LocalAppData% on Windows.
func UserDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" && filepath.IsAbs(dir) {
			return dir, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "AppData", "Local"), nil
	case "darwin":
		return os.UserConfigDir()
	default: // Linux, BSD, etc.
		// XDG spec: relative values must be ignored, not resolved against the CWD.
		if dir := os.Getenv("XDG_DATA_HOME"); dir != "" && filepath.IsAbs(dir) {
			return dir, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share"), nil
	}
}

// UserStateDir returns ~/.local/state on Linux (for logs, history, undo state),
// and falls back to UserDataDir on macOS and Windows.
func UserStateDir() (string, error) {
	switch runtime.GOOS {
	case "windows", "darwin":
		return UserDataDir()
	default: // Linux, BSD, etc.
		// XDG spec: relative values must be ignored, not resolved against the CWD.
		if dir := os.Getenv("XDG_STATE_HOME"); dir != "" && filepath.IsAbs(dir) {
			return dir, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "state"), nil
	}
}

// UserRuntimeDir returns $XDG_RUNTIME_DIR on Linux/BSD (for sockets and pipes).
// If it is unset, it falls back to a per-user directory under os.TempDir(); the
// caller should create it with 0700 permissions before first use. On macOS and
// Windows os.TempDir() is already per-user, so it is returned as-is.
func UserRuntimeDir() string {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		// XDG spec: relative values must be ignored, not resolved against the CWD.
		if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" && filepath.IsAbs(dir) {
			return dir
		}
		return filepath.Join(os.TempDir(), fmt.Sprintf("runtime-%d", os.Getuid()))
	}
	return os.TempDir()
}
