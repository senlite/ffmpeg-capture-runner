// SPDX-License-Identifier: MIT

package ffmpeg

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// LocateOptions chooses where the ffmpeg executable is found.
// Resolution order is the explicit flag, then the environment value,
// then ffmpeg/ next to the tool binary, then PATH.
// A flag or environment value that does not exist is a hard miss.
type LocateOptions struct {
	Flag      string
	Env       string
	BinaryDir string
	ExeName   string
	Stat      func(string) (os.FileInfo, error)
	LookPath  func(string) (string, error)
}

// Locate returns the executable path, or E_FFMPEG_NOT_FOUND.
func Locate(opt LocateOptions) (string, error) {
	stat := opt.Stat
	if stat == nil {
		stat = os.Stat
	}
	look := opt.LookPath
	if look == nil {
		look = exec.LookPath
	}
	exe := opt.ExeName
	if exe == "" {
		exe = exeName()
	}
	if opt.Flag != "" {
		return mustExist(opt.Flag, stat)
	}
	if opt.Env != "" {
		return mustExist(opt.Env, stat)
	}
	if opt.BinaryDir != "" {
		beside := filepath.Join(opt.BinaryDir, "ffmpeg", exe)
		if _, err := stat(beside); err == nil {
			return beside, nil
		}
	}
	found, err := look(exe)
	if err != nil || found == "" {
		return "", notFound()
	}
	return found, nil
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "ffmpeg.exe"
	}
	return "ffmpeg"
}

func mustExist(path string, stat func(string) (os.FileInfo, error)) (string, error) {
	if _, err := stat(path); err != nil {
		return "", notFound()
	}
	return path, nil
}

func notFound() error {
	return &protocol.Error{Code: protocol.EFFMPEGNotFound, Message: "ffmpeg was not found"}
}
