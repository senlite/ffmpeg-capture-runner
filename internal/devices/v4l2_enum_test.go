// SPDX-License-Identifier: MIT

package devices_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/devices"
)

func TestDefaultV4L2Roots(t *testing.T) {
	if devices.DefaultDevRoot != "/dev" || devices.DefaultSysRoot != "/sys" {
		t.Fatalf("roots %s %s", devices.DefaultDevRoot, devices.DefaultSysRoot)
	}
}

func TestListV4L2SysfsTree(t *testing.T) {
	base := filepath.Join(repoRoot(t), "testdata", "devices", "v4l2-sys")
	got, err := devices.ListV4L2(filepath.Join(base, "dev"), filepath.Join(base, "sys"))
	if err != nil {
		t.Fatal(err)
	}
	want := []devices.Device{
		{Kind: "v4l2", Name: "UVC Camera", AltName: "/dev/video0", Type: "video"},
		{Kind: "v4l2", Name: "Platform Camera", AltName: "/dev/video2", Type: "video"},
		{Kind: "v4l2", Name: "Lone Secondary", AltName: "/dev/video3", Type: "video"},
		{Kind: "v4l2", Name: "Ten", AltName: "/dev/video10", Type: "video"},
	}
	equalDevices(t, got, want)
}

func TestListV4L2EmptyMissingAndMetadata(t *testing.T) {
	dir := t.TempDir()
	dev := filepath.Join(dir, "dev")
	sys := filepath.Join(dir, "sys")
	if err := os.Mkdir(dev, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := devices.ListV4L2(dev, sys)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty dev: got %#v err %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dev, "media0"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = devices.ListV4L2(dev, sys)
	if err != nil || len(got) != 0 {
		t.Fatalf("media only: got %#v err %v", got, err)
	}
	_, err = devices.ListV4L2(filepath.Join(dir, "missing"), sys)
	if err == nil {
		t.Fatal("missing dev root returned no error")
	}

	writeNode(t, dev, sys, "video0", "Meta A", "1", "same-usb")
	writeNode(t, dev, sys, "video1", "Meta B", "2", "same-usb")
	got, err = devices.ListV4L2(dev, sys)
	if err != nil || len(got) != 0 {
		t.Fatalf("metadata siblings: got %#v err %v", got, err)
	}

	writeNode(t, dev, sys, "video4", "No Index", "", "solo-no-index")
	got, err = devices.ListV4L2(dev, sys)
	if err != nil {
		t.Fatal(err)
	}
	want := []devices.Device{
		{Kind: "v4l2", Name: "No Index", AltName: "/dev/video4", Type: "video"},
	}
	equalDevices(t, got, want)
}

func writeNode(t *testing.T, dev, sys, node, name, index, identity string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dev, node), []byte("node\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(sys, "class", "video4linux", node)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "name"), []byte(name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if index != "" {
		if err := os.WriteFile(filepath.Join(dir, "index"), []byte(index+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "device"), []byte(identity+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
