// SPDX-License-Identifier: MIT

package devices_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/devices"
)

func TestParseDShowFixture(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("dshow device fixtures run on windows")
	}
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "testdata", "devices", "dshow.txt"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := devices.ParseDShow(string(body))
	if err != nil {
		t.Fatal(err)
	}
	want := []devices.Device{
		{Kind: "dshow", Name: "USB Capture HDMI", AltName: "@device_pnp_usb-534d-2109", Type: "video"},
		{Kind: "dshow", Name: "Integrated Camera", AltName: "@device_pnp_usb-04f2-b6dd", Type: "video"},
		{Kind: "dshow", Name: "Microphone (USB Capture HDMI)", AltName: "@device_cm_wave_1", Type: "audio"},
		{Kind: "dshow", Name: "USB Capture Audio", AltName: "", Type: "audio"},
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

func repoRoot(t *testing.T) string {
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
