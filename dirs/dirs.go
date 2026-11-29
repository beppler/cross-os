package dirs

import (
	"os"
	"path/filepath"
	"runtime"
)

// UserConfigDir returns ~/.config on Linux, ~/Library/Application Support on macOS,
// and %AppData% on Windows.
func UserConfigDir() (string, error) {
	return os.UserConfigDir()
}

// UserCacheDir returns ~/.cache on Linux, ~/Library/Caches on macOS,
// and %LocalAppData% on Windows.
func UserCacheDir() (string, error) {
	return os.UserCacheDir()
}

// UserDataDir returns ~/.local/share on Linux, ~/Library/Application Support on macOS,
// and %LocalAppData% on Windows.
func UserDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
			return dir, nil
		}
		return os.UserConfigDir()
	case "darwin":
		return os.UserConfigDir()
	default: // Linux, BSD, etc.
		if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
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
		if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
			return dir, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "state"), nil
	}
}

// UserRuntimeDir returns $XDG_RUNTIME_DIR on Linux (for sockets/pipes),
// and falls back to os.TempDir() if unset or on other OSes.
func UserRuntimeDir() string {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
			return dir
		}
	}
	return os.TempDir()
}
