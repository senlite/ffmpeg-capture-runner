// SPDX-License-Identifier: MIT

package argv_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/argv"
	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

func TestRecordGoldenHighLavfi(t *testing.T) {
	got := argv.Record(recordReq(t, "lavfi:testsrc2", "high", "libx264", "none"))
	want := []string{
		"-hide_banner", "-loglevel", "error", "-progress", "pipe:2", "-nostats",
		"-f", "lavfi", "-i", "testsrc2",
		"-filter_complex", "[0:v]split=2[rec][st];[st]fps=5[stl]",
		"-map", "[rec]",
		"-an",
		"-c:v", "libx264", "-preset", "slow", "-crf", "18",
		"-f", "matroska", "file:C:/out/a.rec.mkv",
		"-map", "[stl]", "-c:v", "ppm", "-f", "image2pipe", "pipe:1",
	}
	equalArgs(t, got, want)
}

func TestRecordPresetsAndInputs(t *testing.T) {
	presets := map[string][]string{
		"low":          {"-c:v", "libx264", "-preset", "veryfast", "-crf", "28"},
		"medium":       {"-c:v", "libx264", "-preset", "medium", "-crf", "23"},
		"high":         {"-c:v", "libx264", "-preset", "slow", "-crf", "18"},
		"lossless-ish": {"-c:v", "libx264", "-preset", "medium", "-crf", "0"},
	}
	inputs := []string{
		"lavfi:testsrc2",
		"file:C:/in/a.mp4",
		"dshow:video=USB Capture",
		"v4l2:/dev/video0",
	}
	for _, platform := range []string{"windows", "linux"} {
		for name, bits := range presets {
			for _, in := range inputs {
				req := recordReq(t, in, name, "libx264", "none")
				req.Platform = platform
				got := argv.Record(req)
				if slices.Contains(got, "-nostdin") {
					t.Fatalf("%s %s %s contains -nostdin", platform, name, in)
				}
				if !containsSeq(got, bits) {
					t.Fatalf("%s %s %s missing %v in %v", platform, name, in, bits, got)
				}
				if !containsSeq(got, []string{"-filter_complex", "[0:v]split=2[rec][st];[st]fps=5[stl]"}) {
					t.Fatalf("missing split graph: %v", got)
				}
				if !slices.Contains(got, "file:C:/out/a.rec.mkv") || !slices.Contains(got, "pipe:1") {
					t.Fatalf("missing outputs: %v", got)
				}
			}
		}
	}
	fileGot := argv.Record(recordReq(t, "file:C:/in/a.mp4", "medium", "libx264", "none"))
	if !containsSeq(fileGot, []string{"-i", "file:C:/in/a.mp4"}) {
		t.Fatalf("file input: %v", fileGot)
	}
	dshowGot := argv.Record(recordReq(t, "dshow:video=USB Capture", "medium", "libx264", "none"))
	if !containsSeq(dshowGot, []string{"-f", "dshow", "-i", "video=USB Capture"}) {
		t.Fatalf("dshow input: %v", dshowGot)
	}
	v4lGot := argv.Record(recordReq(t, "v4l2:/dev/video0", "medium", "libx264", "none"))
	if !containsSeq(v4lGot, []string{"-f", "v4l2", "-i", "/dev/video0"}) {
		t.Fatalf("v4l2 input: %v", v4lGot)
	}
}

func TestRecordMPEG4Fallback(t *testing.T) {
	got := argv.Record(recordReq(t, "lavfi:testsrc2", "high", "mpeg4", "none"))
	if !containsSeq(got, []string{"-c:v", "mpeg4", "-q:v", "3"}) {
		t.Fatalf("mpeg4: %v", got)
	}
	for _, bad := range []string{"libx264", "-crf", "-preset"} {
		if slices.Contains(got, bad) {
			t.Fatalf("mpeg4 argv contains %s: %v", bad, got)
		}
	}
}

func TestRemuxGolden(t *testing.T) {
	got := argv.Remux(argv.RemuxRequest{Input: "C:/out/a.rec.mkv", OutputTmp: "C:/out/a.mp4.tmp"})
	want := []string{
		"-hide_banner", "-loglevel", "error",
		"-i", "file:C:/out/a.rec.mkv",
		"-map", "0", "-c", "copy", "-movflags", "+faststart",
		"-f", "mp4", "file:C:/out/a.mp4.tmp",
	}
	equalArgs(t, got, want)
	for _, bad := range []string{"libx264", "mpeg4", "-crf", "-preset"} {
		if slices.Contains(got, bad) {
			t.Fatalf("remux contains %s", bad)
		}
	}
}

func TestStillGoldens(t *testing.T) {
	fileStill := argv.Still(stillReq(t, "file:C:/in/a.mp4", "00:00:02"))
	equalArgs(t, fileStill, []string{
		"-hide_banner", "-loglevel", "error",
		"-i", "file:C:/in/a.mp4",
		"-ss", "00:00:02",
		"-frames:v", "1",
		"file:C:/out/s.png",
	})
	dshow := argv.Still(stillReq(t, "dshow:video=USB Capture", ""))
	equalArgs(t, dshow, []string{
		"-hide_banner", "-loglevel", "error",
		"-f", "dshow", "-i", "video=USB Capture",
		"-frames:v", "1",
		"file:C:/out/s.png",
	})
	v4l := argv.Still(stillReq(t, "v4l2:/dev/video0", ""))
	equalArgs(t, v4l, []string{
		"-hide_banner", "-loglevel", "error",
		"-f", "v4l2", "-i", "/dev/video0",
		"-frames:v", "1",
		"file:C:/out/s.png",
	})
	for _, got := range [][]string{fileStill, dshow, v4l} {
		if slices.Contains(got, "-nostdin") {
			t.Fatalf("still contains -nostdin: %v", got)
		}
	}
}

func recordReq(t *testing.T, in, preset, encoder, audio string) argv.RecordRequest {
	t.Helper()
	src, err := request.ParseSource(in)
	if err != nil {
		t.Fatal(err)
	}
	return argv.RecordRequest{
		Source:     src,
		OutputBase: "C:/out/a",
		Preset:     preset,
		StillFPS:   5,
		Audio:      audio,
		Encoder:    encoder,
		Platform:   "windows",
	}
}

func stillReq(t *testing.T, in, at string) argv.StillRequest {
	t.Helper()
	src, err := request.ParseSource(in)
	if err != nil {
		t.Fatal(err)
	}
	return argv.StillRequest{Source: src, Output: "C:/out/s.png", At: at}
}

func equalArgs(t *testing.T, got, want []string) {
	t.Helper()
	if slices.Equal(got, want) {
		return
	}
	t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
}

func containsSeq(got, seq []string) bool {
	if len(seq) == 0 {
		return true
	}
	for i := 0; i+len(seq) <= len(got); i++ {
		if slices.Equal(got[i:i+len(seq)], seq) {
			return true
		}
	}
	return false
}
