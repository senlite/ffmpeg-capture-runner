// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestProbeCommand(t *testing.T) {
	root := moduleRoot(t)
	ffcr := buildBin(t, root, "./cmd/ffcr")
	fake := buildBin(t, root, "./tools/fakeffmpeg")
	dir := t.TempDir()
	ffmpegBin := filepath.Join(dir, ffmpegName())
	ffprobeBin := filepath.Join(dir, ffprobeName())
	copyFile(t, fake, ffmpegBin)
	copyFile(t, fake, ffprobeBin)
	clip := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(clip, []byte("synthetic"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("file", func(t *testing.T) {
		code, stdout, _ := runFFCR(t, ffcr, nil, "probe", "--input", "file:"+clip, "--json", "--ffmpeg", ffmpegBin)
		if code != 0 {
			t.Fatalf("exit %d\n%s", code, stdout)
		}
		doc := decodeProbe(t, stdout)
		if !doc.OK || doc.Result.DurationS != 5 || doc.Result.Width != 320 || doc.Result.Height != 240 || doc.Result.Codec != "h264" || doc.Result.Format != "mp4" {
			t.Fatalf("%+v", doc)
		}
	})

	t.Run("invalid input", func(t *testing.T) {
		logPath := filepath.Join(t.TempDir(), "argv.json")
		code, stdout, _ := runFFCR(t, ffcr, []string{"FFCR_FAKE_ARGV_LOG=" + logPath}, "probe", "--input", "http://example.invalid/a.mp4", "--json", "--ffmpeg", ffmpegBin)
		errDoc := decodeErr(t, stdout)
		if code != 2 || errDoc.Error.Code != "E_INPUT_INVALID" {
			t.Fatalf("exit %d %+v", code, errDoc)
		}
		if _, err := os.Stat(logPath); err == nil {
			t.Fatal("ffmpeg was spawned for an invalid input")
		}
	})

	t.Run("ffprobe failure", func(t *testing.T) {
		code, stdout, _ := runFFCR(t, ffcr, []string{"FFCR_FAKE_EXIT=1"}, "probe", "--input", "file:"+clip, "--json", "--ffmpeg", ffmpegBin)
		errDoc := decodeErr(t, stdout)
		if code != 5 || errDoc.Error.Code != "E_FFMPEG_FAILED" {
			t.Fatalf("exit %d %+v", code, errDoc)
		}
	})

	t.Run("ffprobe missing", func(t *testing.T) {
		alone := t.TempDir()
		only := filepath.Join(alone, ffmpegName())
		copyFile(t, fake, only)
		code, stdout, _ := runFFCR(t, ffcr, nil, "probe", "--input", "file:"+clip, "--json", "--ffmpeg", only)
		errDoc := decodeErr(t, stdout)
		if code != 3 || errDoc.Error.Code != "E_FFMPEG_NOT_FOUND" {
			t.Fatalf("exit %d %+v", code, errDoc)
		}
	})
}

func decodeProbe(t *testing.T, stdout []byte) probeDoc {
	t.Helper()
	var doc probeDoc
	if err := json.Unmarshal(stdout, &doc); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	return doc
}

func decodeErr(t *testing.T, stdout []byte) errDoc {
	t.Helper()
	var doc errDoc
	if err := json.Unmarshal(stdout, &doc); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	return doc
}

type probeDoc struct {
	OK     bool `json:"ok"`
	Result struct {
		DurationS float64 `json:"duration_s"`
		Width     int     `json:"width"`
		Height    int     `json:"height"`
		Codec     string  `json:"codec"`
		Format    string  `json:"format"`
	} `json:"result"`
}

type errDoc struct {
	OK    bool `json:"ok"`
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

func ffmpegName() string {
	if runtime.GOOS == "windows" {
		return "ffmpeg.exe"
	}
	return "ffmpeg"
}

func ffprobeName() string {
	if runtime.GOOS == "windows" {
		return "ffprobe.exe"
	}
	return "ffprobe"
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, raw, 0o755); err != nil {
		t.Fatal(err)
	}
}
