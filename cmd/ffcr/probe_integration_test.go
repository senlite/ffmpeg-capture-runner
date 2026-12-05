//go:build integration

// SPDX-License-Identifier: MIT

package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProbePinnedFile(t *testing.T) {
	root := moduleRoot(t)
	ffmpeg := pinnedFFmpeg(t, root)
	ffcr := buildBin(t, root, "./cmd/ffcr")
	dir := t.TempDir()
	clip := filepath.Join(dir, "clip.mp4")
	makeLavfiClip(t, ffmpeg, clip, 320, 240, 5)
	code, stdout := runFFCRWait(t, ffcr, 20*time.Second, "probe",
		"--input", "file:"+clip,
		"--json",
		"--ffmpeg", ffmpeg,
	)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stdout)
	}
	doc := decodeProbe(t, stdout)
	if !doc.OK || doc.Result.Width != 320 || doc.Result.Height != 240 || doc.Result.Codec != "h264" {
		t.Fatalf("%+v", doc)
	}
	if doc.Result.DurationS < 4.5 || doc.Result.DurationS > 5.5 {
		t.Fatalf("duration %v", doc.Result.DurationS)
	}
	if !strings.Contains(doc.Result.Format, "mp4") {
		t.Fatalf("format %s", doc.Result.Format)
	}
}
