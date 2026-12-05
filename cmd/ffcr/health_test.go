// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestHealthJSON(t *testing.T) {
	root := moduleRoot(t)
	ffcr := buildBin(t, root, "./cmd/ffcr")
	fake := buildBin(t, root, "./tools/fakeffmpeg")

	t.Run("available", func(t *testing.T) {
		code, doc, elapsed := runHealth(t, ffcr, fake, nil)
		if code != 0 || doc.Status != "available" {
			t.Fatalf("code %d status %s reasons %v", code, doc.Status, doc.Reasons)
		}
		if elapsed > 2*time.Second {
			t.Fatalf("health took %s", elapsed)
		}
		if !doc.OK || doc.Capabilities.HTTP {
			t.Fatalf("ok %v http %v", doc.OK, doc.Capabilities.HTTP)
		}
		if doc.Tool.Name != "ffmpeg-capture-runner" || doc.Tool.Version != "0.1.0" || doc.Protocol.Current != "1" {
			t.Fatalf("tool %+v protocol %+v", doc.Tool, doc.Protocol)
		}
		if doc.FFmpeg.License != "GPL" || !contains(doc.FFmpeg.Encoders, "libx264") {
			t.Fatalf("ffmpeg %+v", doc.FFmpeg)
		}
		if !contains(doc.FFmpeg.InputFormats, "lavfi") {
			t.Fatalf("formats %v", doc.FFmpeg.InputFormats)
		}
		if len(doc.Reasons) != 0 {
			t.Fatalf("reasons %v", doc.Reasons)
		}
	})

	t.Run("no x264", func(t *testing.T) {
		code, doc, elapsed := runHealth(t, ffcr, fake, []string{"FFCR_FAKE_NO_X264=1"})
		if code != 0 || doc.Status != "degraded" || !contains(doc.Reasons, "no_x264") {
			t.Fatalf("code %d status %s reasons %v", code, doc.Status, doc.Reasons)
		}
		if doc.Capabilities.HTTP || elapsed > 2*time.Second {
			t.Fatalf("http %v elapsed %s", doc.Capabilities.HTTP, elapsed)
		}
	})

	t.Run("checksum mismatch", func(t *testing.T) {
		dir := t.TempDir()
		copied := filepath.Join(dir, filepath.Base(fake))
		raw, err := os.ReadFile(fake)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(copied, raw, 0o755); err != nil {
			t.Fatal(err)
		}
		sums := "0000000000000000000000000000000000000000000000000000000000000000  " + filepath.Base(copied) + "\n"
		if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(sums), 0o644); err != nil {
			t.Fatal(err)
		}
		code, doc, _ := runHealth(t, ffcr, copied, nil)
		if code != 0 || doc.Status != "degraded" || !contains(doc.Reasons, "ffmpeg_checksum_mismatch") {
			t.Fatalf("code %d status %s reasons %v", code, doc.Status, doc.Reasons)
		}
		if doc.Capabilities.HTTP {
			t.Fatal("http must be false")
		}
	})

	t.Run("missing", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.exe")
		code, doc, elapsed := runHealth(t, ffcr, missing, nil)
		if code != 3 || doc.Status != "unavailable" || !contains(doc.Reasons, "ffmpeg_not_found") {
			t.Fatalf("code %d status %s reasons %v", code, doc.Status, doc.Reasons)
		}
		if doc.Capabilities.HTTP || elapsed > 2*time.Second {
			t.Fatalf("http %v elapsed %s", doc.Capabilities.HTTP, elapsed)
		}
	})

	t.Run("hang", func(t *testing.T) {
		code, doc, elapsed := runHealth(t, ffcr, fake, []string{"FFCR_FAKE_HANG=1"})
		if elapsed > 2*time.Second {
			t.Fatalf("health took %s", elapsed)
		}
		if code != 3 || doc.Status != "unavailable" {
			t.Fatalf("code %d status %s reasons %v", code, doc.Status, doc.Reasons)
		}
		if doc.Capabilities.HTTP {
			t.Fatal("http must be false")
		}
	})
}

func TestVersionDoesNotSpawnFFmpeg(t *testing.T) {
	root := moduleRoot(t)
	ffcr := buildBin(t, root, "./cmd/ffcr")
	fake := buildBin(t, root, "./tools/fakeffmpeg")
	logPath := filepath.Join(t.TempDir(), "argv.json")
	code, stdout, elapsed := runFFCR(t, ffcr, []string{"FFCR_FAKE_ARGV_LOG=" + logPath}, "version", "--json", "--ffmpeg", fake)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stdout)
	}
	if elapsed > time.Second {
		t.Fatalf("version took %s", elapsed)
	}
	var doc healthDoc
	if err := json.Unmarshal(stdout, &doc); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	if doc.Tool.Name != "ffmpeg-capture-runner" || doc.Tool.Version != "0.1.0" || doc.Protocol.Current != "1" {
		t.Fatalf("%+v", doc)
	}
	if _, err := os.Stat(logPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("version spawned ffmpeg, stat err %v", err)
	}
}

type healthDoc struct {
	OK      bool     `json:"ok"`
	Status  string   `json:"status"`
	Reasons []string `json:"reasons"`
	Tool    struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		License string `json:"license"`
	} `json:"tool"`
	Protocol struct {
		Current string `json:"current"`
	} `json:"protocol"`
	FFmpeg struct {
		License      string   `json:"license"`
		Encoders     []string `json:"encoders"`
		InputFormats []string `json:"input_formats"`
	} `json:"ffmpeg"`
	Capabilities struct {
		HTTP bool `json:"http"`
	} `json:"capabilities"`
}

func runHealth(t *testing.T, ffcr, ffmpeg string, extra []string) (int, healthDoc, time.Duration) {
	t.Helper()
	code, stdout, elapsed := runFFCR(t, ffcr, extra, "health", "--json", "--ffmpeg", ffmpeg)
	var doc healthDoc
	if err := json.Unmarshal(stdout, &doc); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	var raw map[string]any
	if err := json.Unmarshal(stdout, &raw); err != nil {
		t.Fatal(err)
	}
	caps, _ := raw["capabilities"].(map[string]any)
	if _, ok := caps["http"]; !ok {
		t.Fatalf("capabilities.http missing: %s", stdout)
	}
	return code, doc, elapsed
}

func runFFCR(t *testing.T, bin string, extra []string, args ...string) (int, []byte, time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(os.Environ(), extra...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	err := cmd.Run()
	elapsed := time.Since(start)
	if elapsed > 5*time.Second {
		t.Fatalf("command exceeded 5s: %s", elapsed)
	}
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("run: %v\n%s", err, stderr.String())
		}
		code = exitErr.ExitCode()
	}
	return code, stdout.Bytes(), elapsed
}

func buildBin(t *testing.T, root, pkg string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "bin.exe")
	cmd := exec.Command("go", "build", "-o", out, pkg)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build %s: %v\n%s", pkg, err, raw)
	}
	return out
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
