//go:build integration

// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func TestStillFromLiveLavfi(t *testing.T) {
	root := moduleRoot(t)
	ffmpeg := pinnedFFmpeg(t, root)
	ffcr := buildBin(t, root, "./cmd/ffcr")
	pngPath := filepath.Join(t.TempDir(), "frame.png")
	code, stdout := runFFCRWait(t, ffcr, 20*time.Second, "still",
		"--input", "lavfi:testsrc2=size=160x120:rate=10",
		"--output", pngPath,
		"--json",
		"--ffmpeg", ffmpeg,
	)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stdout)
	}
	width, height := pngSize(t, pngPath)
	if width != 160 || height != 120 {
		t.Fatalf("png size %dx%d", width, height)
	}
	var doc struct {
		OK     bool `json:"ok"`
		Result struct {
			Width  int     `json:"width"`
			Height int     `json:"height"`
			AtS    float64 `json:"at_s"`
		} `json:"result"`
	}
	if err := json.Unmarshal(stdout, &doc); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	if !doc.OK || doc.Result.Width != 160 || doc.Result.Height != 120 || doc.Result.AtS != 0 {
		t.Fatalf("result %+v", doc)
	}
}
