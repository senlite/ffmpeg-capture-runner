// SPDX-License-Identifier: MIT

package request_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

func TestValidateOutput(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "clip.mp4")
	if err := request.ValidateOutput(video, request.OutputOptions{Kind: request.OutputVideo}); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateOutput(filepath.Join(dir, "clip.mkv"), request.OutputOptions{Kind: request.OutputVideo}); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateOutput(filepath.Join(dir, "still.png"), request.OutputOptions{Kind: request.OutputStill}); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateOutput(filepath.Join(dir, "still.jpg"), request.OutputOptions{Kind: request.OutputStill}); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateOutput(filepath.Join(dir, "my clip.mp4"), request.OutputOptions{Kind: request.OutputVideo}); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateOutput(filepath.Join(dir, "画面.mp4"), request.OutputOptions{Kind: request.OutputVideo}); err != nil {
		t.Fatal(err)
	}

	mustCode(t, request.ValidateOutput(filepath.Join(dir, "notes.txt"), request.OutputOptions{Kind: request.OutputVideo}), protocol.EPathInvalid)
	mustCode(t, request.ValidateOutput(filepath.Join(dir, "clip.mp4"), request.OutputOptions{Kind: request.OutputStill}), protocol.EPathInvalid)
	mustCode(t, request.ValidateOutput(filepath.Join(dir, "missing", "clip.mp4"), request.OutputOptions{Kind: request.OutputVideo}), protocol.EPathInvalid)
	mustCode(t, request.ValidateOutput("clip.mp4", request.OutputOptions{Kind: request.OutputVideo}), protocol.EPathInvalid)
	mustCode(t, request.ValidateOutput(filepath.Join(dir, "-clip.mp4"), request.OutputOptions{Kind: request.OutputVideo}), protocol.EPathInvalid)
	mustCode(t, request.ValidateOutput("pipe:clip.mp4", request.OutputOptions{Kind: request.OutputVideo}), protocol.EPathInvalid)
	mustCode(t, request.ValidateOutput(filepath.Join(dir, "a\x00.mp4"), request.OutputOptions{Kind: request.OutputVideo}), protocol.EPathInvalid)

	if err := os.WriteFile(video, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustCode(t, request.ValidateOutput(video, request.OutputOptions{Kind: request.OutputVideo}), protocol.EExists)
	if err := request.ValidateOutput(video, request.OutputOptions{Kind: request.OutputVideo, Overwrite: true}); err != nil {
		t.Fatal(err)
	}

	sub := filepath.Join(dir, "out")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateOutput(filepath.Join("out", "b.mkv"), request.OutputOptions{Kind: request.OutputVideo, Root: dir}); err != nil {
		t.Fatal(err)
	}
	mustCode(t, request.ValidateOutput(filepath.Join("..", "b.mkv"), request.OutputOptions{Kind: request.OutputVideo, Root: dir}), protocol.EPathInvalid)
}

func mustCode(t *testing.T, err error, code protocol.Code) {
	t.Helper()
	var pe *protocol.Error
	if !errors.As(err, &pe) || pe.Code != code {
		t.Fatalf("got %v want %s", err, code)
	}
}
