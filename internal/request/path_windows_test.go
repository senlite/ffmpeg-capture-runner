//go:build windows

// SPDX-License-Identifier: MIT

package request_test

import (
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

func TestWindowsOutputShapes(t *testing.T) {
	cases := []string{
		`C:\out\a file.mp4`,
		`C:\out\画面.mkv`,
		`\\server\share\clip.mp4`,
		`\\?\C:\out\clip.mp4`,
	}
	for _, path := range cases {
		if err := request.OutputShapeError(path, request.OutputVideo); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
}
