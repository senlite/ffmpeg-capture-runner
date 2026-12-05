// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"time"

	"github.com/senlite/ffmpeg-capture-runner/internal/ffmpeg"
	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
	"github.com/senlite/ffmpeg-capture-runner/internal/still"
)

func cmdStill(args []string) int {
	flags, err := parseStillArgs(args)
	if err != nil {
		return writeFailure("still", err)
	}
	bin, err := ffmpeg.Locate(ffmpeg.LocateOptions{
		Flag:      flags.ffmpeg,
		Env:       osGetenvFFMPEG(),
		BinaryDir: executableDir(),
	})
	if err != nil {
		return writeFailure("still", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := still.Grab(ctx, still.Request{
		FFmpeg:    bin,
		Input:     flags.input,
		Output:    flags.output,
		At:        flags.at,
		Format:    flags.format,
		Overwrite: flags.overwrite,
	})
	if err != nil {
		return writeFailure("still", err)
	}
	return writeOK("still", map[string]any{
		"output": result.Output,
		"width":  result.Width,
		"height": result.Height,
		"at_s":   result.AtS,
	})
}

type stillFlags struct {
	input     string
	output    string
	at        string
	format    string
	ffmpeg    string
	overwrite bool
}

func parseStillArgs(args []string) (stillFlags, error) {
	var flags stillFlags
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
		case "--overwrite":
			flags.overwrite = true
		case "--input", "--output", "--at", "--format", "--ffmpeg":
			if i+1 >= len(args) || args[i+1] == "" {
				return stillFlags{}, &protocol.Error{Code: protocol.EUsage, Message: "missing value for " + args[i]}
			}
			i++
			switch args[i-1] {
			case "--input":
				flags.input = args[i]
			case "--output":
				flags.output = args[i]
			case "--at":
				flags.at = args[i]
			case "--format":
				flags.format = args[i]
			case "--ffmpeg":
				flags.ffmpeg = args[i]
			}
		default:
			return stillFlags{}, &protocol.Error{Code: protocol.EUsage, Message: "unknown still option"}
		}
	}
	if flags.input == "" || flags.output == "" {
		return stillFlags{}, &protocol.Error{Code: protocol.EUsage, Message: "still needs --input and --output"}
	}
	return flags, nil
}
