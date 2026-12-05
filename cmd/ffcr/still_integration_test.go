//go:build integration

// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestStillAtTwoSecondsAndPastEnd(t *testing.T) {
	root := moduleRoot(t)
	ffmpeg := pinnedFFmpeg(t, root)
	ffcr := buildBin(t, root, "./cmd/ffcr")
	dir := t.TempDir()
	clip := filepath.Join(dir, "clip.mp4")
	makeLavfiClip(t, ffmpeg, clip, 320, 240, 5)

	pngPath := filepath.Join(dir, "frame.png")
	code, stdout := runFFCRWait(t, ffcr, 20*time.Second, "still",
		"--input", "file:"+clip,
		"--output", pngPath,
		"--at", "00:00:02",
		"--json",
		"--ffmpeg", ffmpeg,
	)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stdout)
	}
	width, height := pngSize(t, pngPath)
	if width != 320 || height != 240 {
		t.Fatalf("png size %dx%d", width, height)
	}
	var okDoc struct {
		OK     bool `json:"ok"`
		Result struct {
			Width  int     `json:"width"`
			Height int     `json:"height"`
			AtS    float64 `json:"at_s"`
		} `json:"result"`
	}
	if err := json.Unmarshal(stdout, &okDoc); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	if !okDoc.OK || okDoc.Result.Width != 320 || okDoc.Result.Height != 240 || okDoc.Result.AtS != 2 {
		t.Fatalf("result %+v", okDoc)
	}

	late := filepath.Join(dir, "late.png")
	code, stdout = runFFCRWait(t, ffcr, 20*time.Second, "still",
		"--input", "file:"+clip,
		"--output", late,
		"--at", "00:00:12",
		"--json",
		"--ffmpeg", ffmpeg,
	)
	if code != 5 {
		t.Fatalf("exit %d\n%s", code, stdout)
	}
	var errDoc struct {
		OK    bool `json:"ok"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(stdout, &errDoc); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	if errDoc.OK || errDoc.Error.Code != "E_SEEK_OUT_OF_RANGE" {
		t.Fatalf("error doc %+v", errDoc)
	}
	if _, err := os.Stat(late); err == nil {
		t.Fatal("late still was written")
	}
}

func pinnedFFmpeg(t *testing.T, root string) string {
	t.Helper()
	name := "ffmpeg"
	if runtime.GOOS == "windows" {
		name = "ffmpeg.exe"
	}
	path := filepath.Join(root, "tools", "ffmpeg", name)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("pinned ffmpeg: %v", err)
	}
	return path
}

func makeLavfiClip(t *testing.T, ffmpeg, dest string, width, height, seconds int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	spec := fmt.Sprintf("testsrc2=size=%dx%d:rate=30:duration=%d", width, height, seconds)
	cmd := exec.CommandContext(ctx, ffmpeg,
		"-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", spec,
		"-pix_fmt", "yuv420p",
		"-c:v", "libx264",
		dest,
	)
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make clip: %v\n%s", err, raw)
	}
}

func pngSize(t *testing.T, path string) (int, int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Width, cfg.Height
}

func runFFCRWait(t *testing.T, bin string, wait time.Duration, args ...string) (int, []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("timed out after %s\n%s", wait, stderr.String())
	}
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("run: %v\n%s", err, stderr.String())
		}
		code = exitErr.ExitCode()
	}
	return code, stdout.Bytes()
}
