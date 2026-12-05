// SPDX-License-Identifier: MIT

package devices_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/devices"
)

func FuzzParseDShow(f *testing.F) {
	root := repoRoot(f)
	raw, err := os.ReadFile(filepath.Join(root, "testdata", "devices", "dshow-n8.1.4.txt"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(raw))
	f.Add(string(stripLeadingHashLines(raw)))
	legacy, err := os.ReadFile(filepath.Join(root, "testdata", "devices", "dshow.txt"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(legacy))
	f.Add("")
	f.Add("[in#0 @ 0] \"Caméra\" (video)\r\n[in#0 @ 0]   Alternative name \"@device_crlf\"\r\n")
	f.Fuzz(func(t *testing.T, text string) {
		got, _ := devices.ParseDShow(text)
		assertAttached(t, got)
	})
}

func assertAttached(t *testing.T, got []devices.Device) {
	t.Helper()
	for i, d := range got {
		if d.Name == "" {
			t.Fatalf("device %d has an empty name", i)
		}
		if d.AltName != "" && d.Name == "" {
			t.Fatalf("alternative name %q is not attached to a device", d.AltName)
		}
	}
}
