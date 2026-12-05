// SPDX-License-Identifier: MIT

// Command ffcr records video and grabs stills by running the ffmpeg executable.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/senlite/ffmpeg-capture-runner/internal/ffmpeg"
	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "version":
		return writeJSON(os.Stdout, ffmpeg.Version())
	case "still":
		return cmdStill(args[1:])
	case "probe":
		return cmdProbe(args[1:])
	case "health":
		flag, code := ffmpegFlag(args[1:])
		if code != 0 {
			return code
		}
		exe, err := os.Executable()
		dir := ""
		if err == nil {
			dir = filepath.Dir(exe)
		}
		envValue := os.Getenv("FFCR_FFMPEG")
		report, exitCode := ffmpeg.Health(flag, envValue, dir, os.Environ())
		if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
			fmt.Fprintln(os.Stderr, "ffcr: "+err.Error())
			return protocol.ExitCode(protocol.EInternal)
		}
		return exitCode
	default:
		return usage()
	}
}

func writeJSON(w *os.File, value any) int {
	if err := json.NewEncoder(w).Encode(value); err != nil {
		fmt.Fprintln(os.Stderr, "ffcr: "+err.Error())
		return protocol.ExitCode(protocol.EInternal)
	}
	return 0
}

func ffmpegFlag(args []string) (string, int) {
	flag := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
		case "--ffmpeg":
			i++
			if i >= len(args) || args[i] == "" {
				return "", usage()
			}
			flag = args[i]
		default:
			if len(args[i]) > len("--ffmpeg=") && args[i][:len("--ffmpeg=")] == "--ffmpeg=" {
				flag = args[i][len("--ffmpeg="):]
				continue
			}
			return "", usage()
		}
	}
	return flag, 0
}

func usage() int {
	fmt.Fprintln(os.Stderr, "ffcr: usage: ffcr version|health|still|probe [--json] [--ffmpeg PATH]")
	return protocol.ExitCode(protocol.EUsage)
}
