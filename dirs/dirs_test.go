package dirs_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"go.beppler.dev.br/cross-os/dirs"
)

func TestUserDataDir(t *testing.T) {
	switch runtime.GOOS {
	case "windows":
		t.Run("uses LOCALAPPDATA when set", func(t *testing.T) {
			custom := `C:\Custom\LocalAppData`
			t.Setenv("LOCALAPPDATA", custom)

			got, err := dirs.UserDataDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != custom {
				t.Errorf("got %q, want %q", got, custom)
			}
		})

		t.Run("falls back to AppData\\Local when LOCALAPPDATA is empty", func(t *testing.T) {
			t.Setenv("LOCALAPPDATA", "")

			home, err := os.UserHomeDir()
			if err != nil {
				t.Skipf("os.UserHomeDir unavailable: %v", err)
			}
			want := filepath.Join(home, "AppData", "Local")

			got, err := dirs.UserDataDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})

	case "darwin":
		t.Run("matches UserConfigDir on macOS", func(t *testing.T) {
			want, err := os.UserConfigDir()
			if err != nil {
				t.Skipf("os.UserConfigDir unavailable: %v", err)
			}

			got, err := dirs.UserDataDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})

	default: // Linux, BSD, etc.
		t.Run("uses XDG_DATA_HOME when set", func(t *testing.T) {
			custom := "/tmp/custom-xdg-data"
			t.Setenv("XDG_DATA_HOME", custom)

			got, err := dirs.UserDataDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != custom {
				t.Errorf("got %q, want %q", got, custom)
			}
		})

		t.Run("falls back to ~/.local/share when XDG_DATA_HOME is empty", func(t *testing.T) {
			fakeHome := "/tmp/fake-home"
			t.Setenv("HOME", fakeHome)
			t.Setenv("XDG_DATA_HOME", "")

			got, err := dirs.UserDataDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := filepath.Join(fakeHome, ".local", "share")
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})

		t.Run("ignores relative XDG_DATA_HOME", func(t *testing.T) {
			fakeHome := "/tmp/fake-home"
			t.Setenv("HOME", fakeHome)
			t.Setenv("XDG_DATA_HOME", "relative/path")

			got, err := dirs.UserDataDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := filepath.Join(fakeHome, ".local", "share")
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestUserStateDir(t *testing.T) {
	switch runtime.GOOS {
	case "windows", "darwin":
		t.Run("matches UserDataDir on Windows and macOS", func(t *testing.T) {
			want, err := dirs.UserDataDir()
			if err != nil {
				t.Fatalf("unexpected error from UserDataDir: %v", err)
			}

			got, err := dirs.UserStateDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})

	default: // Linux, BSD, etc.
		t.Run("uses XDG_STATE_HOME when set", func(t *testing.T) {
			custom := "/tmp/custom-xdg-state"
			t.Setenv("XDG_STATE_HOME", custom)

			got, err := dirs.UserStateDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != custom {
				t.Errorf("got %q, want %q", got, custom)
			}
		})

		t.Run("falls back to ~/.local/state when XDG_STATE_HOME is empty", func(t *testing.T) {
			fakeHome := "/tmp/fake-home"
			t.Setenv("HOME", fakeHome)
			t.Setenv("XDG_STATE_HOME", "")

			got, err := dirs.UserStateDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := filepath.Join(fakeHome, ".local", "state")
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})

		t.Run("ignores relative XDG_STATE_HOME", func(t *testing.T) {
			fakeHome := "/tmp/fake-home"
			t.Setenv("HOME", fakeHome)
			t.Setenv("XDG_STATE_HOME", "relative/path")

			got, err := dirs.UserStateDir()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := filepath.Join(fakeHome, ".local", "state")
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestUserRuntimeDir(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		t.Run("returns os.TempDir on Windows and macOS", func(t *testing.T) {
			got := dirs.UserRuntimeDir()
			want := os.TempDir()
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
		return
	}

	t.Run("uses XDG_RUNTIME_DIR when set", func(t *testing.T) {
		custom := "/run/user/1000"
		t.Setenv("XDG_RUNTIME_DIR", custom)

		got := dirs.UserRuntimeDir()
		if got != custom {
			t.Errorf("got %q, want %q", got, custom)
		}
	})

	t.Run("falls back to a per-user temp dir when XDG_RUNTIME_DIR is empty", func(t *testing.T) {
		t.Setenv("XDG_RUNTIME_DIR", "")

		got := dirs.UserRuntimeDir()
		want := filepath.Join(os.TempDir(), fmt.Sprintf("runtime-%d", os.Getuid()))
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("ignores relative XDG_RUNTIME_DIR", func(t *testing.T) {
		t.Setenv("XDG_RUNTIME_DIR", "relative/path")

		got := dirs.UserRuntimeDir()
		want := filepath.Join(os.TempDir(), fmt.Sprintf("runtime-%d", os.Getuid()))
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
