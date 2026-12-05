// SPDX-License-Identifier: MIT

// Package still grabs one frame by running the ffmpeg executable.
package still

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/senlite/ffmpeg-capture-runner/internal/argv"
	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

// Request is one still grab.
type Request struct {
	FFmpeg    string
	FFprobe   string
	Input     string
	Output    string
	At        string
	Format    string
	Overwrite bool
}

// Result describes the image that was written.
type Result struct {
	Output string
	Width  int
	Height int
	AtS    float64
}

// Grab writes one frame from a file or a live source.
// A file still needs At. A timestamp at or past the file duration returns
// E_SEEK_OUT_OF_RANGE and does not create the output.
// A live still takes the next frame and reports AtS 0.
func Grab(ctx context.Context, req Request) (Result, error) {
	if req.FFmpeg == "" {
		return Result{}, &protocol.Error{Code: protocol.EFFMPEGNotFound, Message: "ffmpeg was not found"}
	}
	src, err := request.ParseSource(req.Input)
	if err != nil {
		return Result{}, err
	}
	if err := request.ValidateOutput(req.Output, request.OutputOptions{Overwrite: req.Overwrite, Kind: request.OutputStill}); err != nil {
		return Result{}, err
	}
	if req.Format != "" && !formatMatches(req.Format, req.Output) {
		return Result{}, &protocol.Error{Code: protocol.EUsage, Message: "format does not match the output name"}
	}

	atS := 0.0
	atText := ""
	if src.Kind == request.SourceFile {
		if req.At == "" {
			return Result{}, &protocol.Error{Code: protocol.EUsage, Message: "a file still needs a timestamp"}
		}
		at, err := request.ParseTimestamp(req.At)
		if err != nil {
			return Result{}, err
		}
		duration, err := mediaDuration(ctx, probeExe(req), src.Path)
		if err != nil {
			return Result{}, err
		}
		atS = at.Seconds()
		if atS >= duration {
			return Result{}, &protocol.Error{
				Code:    protocol.ESeekOutOfRange,
				Message: "timestamp is past the end of the file",
				Detail:  map[string]any{"at_s": atS, "duration_s": duration},
			}
		}
		atText = req.At
		src.Path = filepath.ToSlash(src.Path)
	} else if req.At != "" {
		return Result{}, &protocol.Error{Code: protocol.EUsage, Message: "a live still does not take a timestamp"}
	}

	args := argv.Still(argv.StillRequest{
		Source: src,
		Output: filepath.ToSlash(req.Output),
		At:     atText,
	})
	if err := runFFmpeg(ctx, req.FFmpeg, args); err != nil {
		return Result{}, err
	}
	width, height, err := imageSize(req.Output)
	if err != nil {
		return Result{}, err
	}
	return Result{Output: req.Output, Width: width, Height: height, AtS: atS}, nil
}

func formatMatches(format, output string) bool {
	ext := strings.ToLower(filepath.Ext(output))
	switch strings.ToLower(format) {
	case "png":
		return ext == ".png"
	case "jpg", "jpeg":
		return ext == ".jpg"
	default:
		return false
	}
}

func probeExe(req Request) string {
	if req.FFprobe != "" {
		return req.FFprobe
	}
	name := "ffprobe"
	if runtime.GOOS == "windows" {
		name = "ffprobe.exe"
	}
	return filepath.Join(filepath.Dir(req.FFmpeg), name)
}

func mediaDuration(ctx context.Context, ffprobe, path string) (float64, error) {
	if _, err := os.Stat(ffprobe); err != nil {
		return 0, &protocol.Error{Code: protocol.EFFMPEGNotFound, Message: "ffprobe was not found"}
	}
	cmd := exec.CommandContext(ctx, ffprobe,
		"-hide_banner", "-loglevel", "error",
		"-show_entries", "format=duration",
		"-of", "json",
		"file:"+filepath.ToSlash(path),
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return 0, &protocol.Error{
			Code:    protocol.EFFMPEGFailed,
			Message: "could not read the file duration",
			Detail:  stderrDetail(stderr.String()),
		}
	}
	var doc struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &doc); err != nil || doc.Format.Duration == "" {
		return 0, &protocol.Error{Code: protocol.EStillFailed, Message: "file duration is missing"}
	}
	duration, err := strconv.ParseFloat(doc.Format.Duration, 64)
	if err != nil || duration <= 0 {
		return 0, &protocol.Error{Code: protocol.EStillFailed, Message: "file duration is missing"}
	}
	return duration, nil
}

func runFFmpeg(ctx context.Context, bin string, args []string) error {
	cmd := exec.CommandContext(ctx, bin, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return &protocol.Error{
			Code:    protocol.EStillFailed,
			Message: "still capture failed",
			Detail:  stderrDetail(stderr.String()),
		}
	}
	return nil
}

func imageSize(path string) (int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, &protocol.Error{Code: protocol.EStillFailed, Message: "still file is missing"}
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, &protocol.Error{Code: protocol.EStillFailed, Message: "still file is not an image"}
	}
	return cfg.Width, cfg.Height, nil
}

func stderrDetail(text string) map[string]any {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines = append(lines, line)
		if len(lines) == 20 {
			break
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return map[string]any{"stderr": lines}
}
