// SPDX-License-Identifier: MIT

package ffmpeg_test

import (
	"slices"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/ffmpeg"
)

func TestParseCapabilitiesFromCannedText(t *testing.T) {
	version := "ffmpeg version n8.1.4-fake Copyright (c) 2000-2026 the FFmpeg developers\n" +
		"configuration: --enable-gpl --enable-version3 --enable-libx264\n" +
		"built with gcc (BtbN)\n"
	encoders := " V..... libx264              libx264 H.264\n" +
		" V..... mpeg4                MPEG-4 part 2\n" +
		" V..... png                  PNG\n" +
		" V..... mjpeg                Motion JPEG\n"
	formats := "File formats:\n" +
		" D  dshow            DirectShow\n" +
		" D  lavfi            Libavfilter\n" +
		" D  v4l2             Video4Linux2\n" +
		"  E mp4             MP4\n"

	got := ffmpeg.ParseCapabilities(version, encoders, formats)
	if got.Version != "n8.1.4-fake" {
		t.Fatalf("version %q", got.Version)
	}
	if !got.GPL || got.License != "GPL" {
		t.Fatalf("license %+v", got)
	}
	if got.Build != "BtbN" {
		t.Fatalf("build %q", got.Build)
	}
	if !got.HasLibx264 {
		t.Fatal("expected libx264")
	}
	for _, name := range []string{"libx264", "mpeg4", "png", "mjpeg"} {
		if !slices.Contains(got.Encoders, name) {
			t.Fatalf("encoders %v missing %s", got.Encoders, name)
		}
	}
	for _, name := range []string{"dshow", "lavfi", "v4l2"} {
		if !slices.Contains(got.InputFormats, name) {
			t.Fatalf("formats %v missing %s", got.InputFormats, name)
		}
	}
	if slices.Contains(got.InputFormats, "mp4") {
		t.Fatalf("output-only format leaked into inputs: %v", got.InputFormats)
	}
}

func TestParseCapabilitiesWithoutGPLOrX264(t *testing.T) {
	version := "ffmpeg version n8.1.4-lgpl Copyright (c) 2000-2026 the FFmpeg developers\n" +
		"configuration: --disable-gpl\n"
	encoders := " V..... mpeg4                MPEG-4 part 2\n"
	got := ffmpeg.ParseCapabilities(version, encoders, "")
	if got.GPL || got.HasLibx264 || got.License != "" || got.Build != "" {
		t.Fatalf("%+v", got)
	}
	if slices.Contains(got.Encoders, "libx264") {
		t.Fatalf("encoders %v", got.Encoders)
	}
}
