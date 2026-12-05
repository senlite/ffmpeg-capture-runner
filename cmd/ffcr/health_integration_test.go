//go:build integration

// SPDX-License-Identifier: MIT

package main

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestHealthPinnedFFmpeg(t *testing.T) {
	root := moduleRoot(t)
	name := "ffmpeg"
	if runtime.GOOS == "windows" {
		name = "ffmpeg.exe"
	}
	ffmpeg := filepath.Join(root, "tools", "ffmpeg", name)
	ffcr := buildBin(t, root, "./cmd/ffcr")
	code, doc, elapsed := runHealth(t, ffcr, ffmpeg, nil)
	if code != 0 || doc.Status != "available" {
		t.Fatalf("code %d status %s reasons %v", code, doc.Status, doc.Reasons)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("health took %s", elapsed)
	}
	if doc.Capabilities.HTTP || doc.FFmpeg.License != "GPL" || !contains(doc.FFmpeg.Encoders, "libx264") {
		t.Fatalf("http %v license %s encoders %v", doc.Capabilities.HTTP, doc.FFmpeg.License, doc.FFmpeg.Encoders)
	}
	if doc.Tool.Version != "0.1.0" || doc.Protocol.Current != "1" {
		t.Fatalf("tool %+v protocol %+v", doc.Tool, doc.Protocol)
	}
}
