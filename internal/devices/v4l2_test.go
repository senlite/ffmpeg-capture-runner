// SPDX-License-Identifier: MIT

package devices_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/devices"
)

func TestParseV4L2Fixture(t *testing.T) {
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
	equalDevices(t, got, want)
}

func TestParseV4L2MediaAndMetadata(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "testdata", "devices", "v4l2-media.txt"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := devices.ParseV4L2(string(body))
	if err != nil {
		t.Fatal(err)
	}
	want := []devices.Device{
		{Kind: "v4l2", Name: "USB Capture HDMI", AltName: "/dev/video0", Type: "video"},
		{Kind: "v4l2", Name: "UVC Camera", AltName: "/dev/video1", Type: "video"},
		{Kind: "v4l2", Name: "Platform Camera", AltName: "/dev/video3", Type: "video"},
	}
	equalDevices(t, got, want)
	for _, d := range got {
		if d.AltName == "/dev/media0" || d.AltName == "/dev/video2" || d.Name == "/dev/media0" {
			t.Fatalf("media or metadata node leaked into %#v", got)
		}
	}
}

func TestParseV4L2MediaLineDoesNotRename(t *testing.T) {
	text := "USB Capture HDMI (usb-1):\r\n\t/dev/media0\r\n\t/dev/video0\r\n"
	got, err := devices.ParseV4L2(text)
	if err != nil {
		t.Fatal(err)
	}
	want := []devices.Device{
		{Kind: "v4l2", Name: "USB Capture HDMI", AltName: "/dev/video0", Type: "video"},
	}
	equalDevices(t, got, want)
}

func TestParseV4L2EmptyAndIncompatible(t *testing.T) {
	for _, text := range []string{"", "\n", "\r\n", "   \n\t"} {
		got, err := devices.ParseV4L2(text)
		if err != nil || len(got) != 0 {
			t.Fatalf("%q: got %#v err %v", text, got, err)
		}
	}
	for _, text := range []string{
		"/dev/media0\n",
		"not a listing\n",
		"UVC Camera (usb-1):\n\t/dev/video0 (metadata)\n\t/dev/media0\n",
	} {
		got, err := devices.ParseV4L2(text)
		if len(got) != 0 {
			t.Fatalf("%q: got %#v", text, got)
		}
		wantIncompatible(t, err)
	}
}
