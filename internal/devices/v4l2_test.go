// SPDX-License-Identifier: MIT

package devices_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/devices"
)

func TestParseV4L2Fixture(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("v4l2 device fixtures run on linux")
	}
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "testdata", "devices", "v4l2.txt"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := devices.ParseV4L2(string(body))
	if err != nil {
		t.Fatal(err)
	}
	want := []devices.Device{
		{Kind: "v4l2", Name: "USB Capture HDMI", AltName: "/dev/video0", Type: "video"},
		{Kind: "v4l2", Name: "Platform Camera", AltName: "/dev/video2", Type: "video"},
		{Kind: "v4l2", Name: "Platform Camera", AltName: "/dev/video3", Type: "video"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("device %d got %#v want %#v", i, got[i], want[i])
		}
	}
}
