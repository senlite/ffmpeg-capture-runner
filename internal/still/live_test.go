// SPDX-License-Identifier: MIT

package still_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/still"
)

func TestLiveStillArgvGoldens(t *testing.T) {
	fake := buildFake(t)
	cases := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "lavfi",
			input: "lavfi:testsrc2=size=160x120:rate=10",
			want:  []string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=160x120:rate=10", "-frames:v", "1"},
		},
		{
			name:  "dshow",
			input: "dshow:video=USB Capture",
			want:  []string{"-hide_banner", "-loglevel", "error", "-f", "dshow", "-i", "video=USB Capture", "-frames:v", "1"},
		},
		{
			name:  "dshow audio",
			input: "dshow:video=USB Capture:audio=USB Capture Audio",
			want:  []string{"-hide_banner", "-loglevel", "error", "-f", "dshow", "-i", "video=USB Capture:audio=USB Capture Audio", "-frames:v", "1"},
		},
		{
			name:  "v4l2",
			input: "v4l2:/dev/video0",
			want:  []string{"-hide_banner", "-loglevel", "error", "-f", "v4l2", "-i", "/dev/video0", "-frames:v", "1"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			out := filepath.Join(dir, "frame.png")
			logPath := filepath.Join(dir, "argv.json")
			t.Setenv("FFCR_FAKE_STILL", "1")
			t.Setenv("FFCR_FAKE_WIDTH", "8")
			t.Setenv("FFCR_FAKE_HEIGHT", "6")
			t.Setenv("FFCR_FAKE_EXIT", "0")
			t.Setenv("FFCR_FAKE_ARGV_LOG", logPath)
			result, err := still.Grab(context.Background(), still.Request{
				FFmpeg: fake,
				Input:  tc.input,
				Output: out,
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.Width != 8 || result.Height != 6 || result.AtS != 0 {
				t.Fatalf("result %+v", result)
			}
			body, err := os.ReadFile(logPath)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			if slices.Contains(got, "-ss") || slices.Contains(got, "-nostdin") {
				t.Fatalf("argv %v", got)
			}
			if !slices.Equal(got[:len(tc.want)], tc.want) {
				t.Fatalf("got %v", got)
			}
			wantOut := "file:" + filepath.ToSlash(out)
			if got[len(got)-1] != wantOut {
				t.Fatalf("output arg %s", got[len(got)-1])
			}
		})
	}
}

func buildFake(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "fake.exe")
	cmd := exec.Command("go", "build", "-o", out, "./tools/fakeffmpeg")
	cmd.Dir = moduleRoot(t)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build fake: %v\n%s", err, raw)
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
