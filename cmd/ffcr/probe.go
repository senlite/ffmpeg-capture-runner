// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"time"

	"github.com/senlite/ffmpeg-capture-runner/internal/ffmpeg"
	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

func cmdProbe(args []string) int {
	flags, err := parseProbeArgs(args)
	if err != nil {
		return writeFailure("probe", err)
	}
	src, err := request.ParseSource(flags.input)
	if err != nil {
		return writeFailure("probe", err)
	}
	if src.Kind != request.SourceFile {
		return writeFailure("probe", &protocol.Error{Code: protocol.EUsage, Message: "probe needs a file input"})
	}
	bin, err := ffmpeg.Locate(ffmpeg.LocateOptions{
		Flag:      flags.ffmpeg,
		Env:       osGetenvFFMPEG(),
		BinaryDir: executableDir(),
	})
	if err != nil {
		return writeFailure("probe", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	info, err := ffmpeg.Probe(ctx, ffmpeg.SiblingProbe(bin), src.Path)
	if err != nil {
		return writeFailure("probe", err)
	}
	return writeOK("probe", map[string]any{
		"duration_s": info.DurationS,
		"width":      info.Width,
		"height":     info.Height,
		"codec":      info.Codec,
		"format":     info.FormatName,
	})
}

type probeFlags struct {
	input  string
	ffmpeg string
}

func parseProbeArgs(args []string) (probeFlags, error) {
	var flags probeFlags
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
		case "--input", "--ffmpeg":
			if i+1 >= len(args) || args[i+1] == "" {
				return probeFlags{}, &protocol.Error{Code: protocol.EUsage, Message: "missing value for " + args[i]}
			}
			i++
			switch args[i-1] {
			case "--input":
				flags.input = args[i]
			case "--ffmpeg":
				flags.ffmpeg = args[i]
			}
		default:
			return probeFlags{}, &protocol.Error{Code: protocol.EUsage, Message: "unknown probe option"}
		}
	}
	if flags.input == "" {
		return probeFlags{}, &protocol.Error{Code: protocol.EUsage, Message: "probe needs --input"}
	}
	return flags, nil
}
