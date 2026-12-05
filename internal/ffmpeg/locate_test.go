// SPDX-License-Identifier: MIT

package ffmpeg_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/senlite/ffmpeg-capture-runner/internal/ffmpeg"
	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

func TestLocateOrder(t *testing.T) {
	flagPath := filepath.Join("bin", "from-flag.exe")
	envPath := filepath.Join("bin", "from-env.exe")
	beside := filepath.Join("app", "ffmpeg", "ffmpeg.exe")
	onPath := filepath.Join("path", "ffmpeg.exe")

	t.Run("flag wins", func(t *testing.T) {
		got, err := ffmpeg.Locate(ffmpeg.LocateOptions{
			Flag:      flagPath,
			Env:       envPath,
			BinaryDir: "app",
			ExeName:   "ffmpeg.exe",
			Stat:      exists(flagPath, envPath, beside),
			LookPath: func(string) (string, error) {
				t.Fatal("lookpath should not run when the flag exists")
				return "", nil
			},
		})
		if err != nil || got != flagPath {
			t.Fatalf("got %s err %v", got, err)
		}
	})

	t.Run("missing flag does not fall through", func(t *testing.T) {
		_, err := ffmpeg.Locate(ffmpeg.LocateOptions{
			Flag:    flagPath,
			Env:     envPath,
			ExeName: "ffmpeg.exe",
			Stat:    exists(envPath),
			LookPath: func(string) (string, error) {
				t.Fatal("lookpath should not run when the flag is missing")
				return "", nil
			},
		})
		mustNotFound(t, err)
	})

	t.Run("env", func(t *testing.T) {
		got, err := ffmpeg.Locate(ffmpeg.LocateOptions{
			Env:       envPath,
			BinaryDir: "app",
			ExeName:   "ffmpeg.exe",
			Stat:      exists(envPath, beside),
		})
		if err != nil || got != envPath {
			t.Fatalf("got %s err %v", got, err)
		}
	})

	t.Run("beside binary", func(t *testing.T) {
		got, err := ffmpeg.Locate(ffmpeg.LocateOptions{
			BinaryDir: "app",
			ExeName:   "ffmpeg.exe",
			Stat:      exists(beside),
			LookPath: func(string) (string, error) {
				t.Fatal("lookpath should not run when the sibling exists")
				return "", nil
			},
		})
		if err != nil || got != beside {
			t.Fatalf("got %s err %v", got, err)
		}
	})

	t.Run("path", func(t *testing.T) {
		got, err := ffmpeg.Locate(ffmpeg.LocateOptions{
			BinaryDir: "app",
			ExeName:   "ffmpeg.exe",
			Stat:      exists(),
			LookPath: func(name string) (string, error) {
				if name != "ffmpeg.exe" && name != "ffmpeg" {
					t.Fatalf("name %s", name)
				}
				return onPath, nil
			},
		})
		if err != nil || got != onPath {
			t.Fatalf("got %s err %v", got, err)
		}
	})

	t.Run("missing", func(t *testing.T) {
		_, err := ffmpeg.Locate(ffmpeg.LocateOptions{
			BinaryDir: "app",
			ExeName:   "ffmpeg.exe",
			Stat:      exists(),
			LookPath:  func(string) (string, error) { return "", os.ErrNotExist },
		})
		mustNotFound(t, err)
	})
}

func exists(paths ...string) func(string) (os.FileInfo, error) {
	set := map[string]bool{}
	for _, path := range paths {
		set[path] = true
	}
	return func(path string) (os.FileInfo, error) {
		if set[path] {
			return fileInfo(filepath.Base(path)), nil
		}
		return nil, os.ErrNotExist
	}
}

func mustNotFound(t *testing.T, err error) {
	t.Helper()
	var pe *protocol.Error
	if !errors.As(err, &pe) || pe.Code != protocol.EFFMPEGNotFound || protocol.ExitCode(pe.Code) != 3 {
		t.Fatalf("err = %v", err)
	}
}

type fileInfo string

func (f fileInfo) Name() string       { return string(f) }
func (f fileInfo) Size() int64        { return 1 }
func (f fileInfo) Mode() os.FileMode  { return 0o755 }
func (f fileInfo) ModTime() time.Time { return time.Time{} }
func (f fileInfo) IsDir() bool        { return false }
func (f fileInfo) Sys() any           { return nil }
