// SPDX-License-Identifier: MIT

package argv

import (
	"fmt"
	"strings"

	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

// RecordRequest is the pure input to a recording argument list.
type RecordRequest struct {
	Source     request.Source
	OutputBase string
	Preset     string
	StillFPS   int
	Audio      string
	Encoder    string
	Platform   string
}

// RemuxRequest is a stream-copy remux from MKV to a temporary MP4.
type RemuxRequest struct {
	Input     string
	OutputTmp string
}

// StillRequest grabs one frame from a file or a live source.
type StillRequest struct {
	Source request.Source
	Output string
	At     string
}

// Record builds the recording argument list, including the still-feed split.
func Record(req RecordRequest) []string {
	fps := req.StillFPS
	if fps == 0 {
		fps = 5
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-progress", "pipe:2", "-nostats"}
	args = append(args, inputArgs(req.Source)...)
	args = append(args, "-filter_complex", fmt.Sprintf("[0:v]split=2[rec][st];[st]fps=%d[stl]", fps))
	args = append(args, "-map", "[rec]")
	if req.Audio == "none" {
		args = append(args, "-an")
	} else {
		args = append(args, "-map", "0:a?")
	}
	args = append(args, videoArgs(req.Preset, req.Encoder)...)
	args = append(args, "-f", "matroska", "file:"+req.OutputBase+".rec.mkv")
	args = append(args, "-map", "[stl]", "-c:v", "ppm", "-f", "image2pipe", "pipe:1")
	return args
}

// Remux builds a stream-copy remux with no encoder options.
func Remux(req RemuxRequest) []string {
	return []string{
		"-hide_banner", "-loglevel", "error",
		"-i", "file:" + req.Input,
		"-map", "0", "-c", "copy", "-movflags", "+faststart",
		"-f", "mp4", "file:" + req.OutputTmp,
	}
}

// Still builds a one-frame grab. A timestamp is an accurate seek after the input.
func Still(req StillRequest) []string {
	args := []string{"-hide_banner", "-loglevel", "error"}
	args = append(args, inputArgs(req.Source)...)
	if req.At != "" {
		args = append(args, "-ss", req.At)
	}
	args = append(args, "-frames:v", "1", "file:"+req.Output)
	return args
}

func videoArgs(preset, encoder string) []string {
	if encoder == "mpeg4" {
		return []string{"-c:v", "mpeg4", "-q:v", "3"}
	}
	speed, crf := "medium", "23"
	switch preset {
	case "low":
		speed, crf = "veryfast", "28"
	case "high":
		speed, crf = "slow", "18"
	case "lossless-ish":
		speed, crf = "medium", "0"
	}
	return []string{"-c:v", "libx264", "-preset", speed, "-crf", crf}
}

func inputArgs(src request.Source) []string {
	switch src.Kind {
	case request.SourceFile:
		return []string{"-i", "file:" + src.Path}
	case request.SourceDShow:
		spec := "video=" + src.Video
		if src.Audio != "" {
			spec += ":audio=" + src.Audio
		}
		return []string{"-f", "dshow", "-i", spec}
	case request.SourceV4L2:
		return []string{"-f", "v4l2", "-i", src.Device}
	case request.SourceLavfi:
		return []string{"-f", "lavfi", "-i", strings.TrimPrefix(src.Raw, "lavfi:")}
	default:
		return nil
	}
}
