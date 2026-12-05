// SPDX-License-Identifier: MIT

package devices_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/devices"
	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// Body of testdata/devices/dshow-n8.1.4.txt after the leading # lines.
// That body is the pinned listing with CRLF kept byte for byte.
const dshowPinnedBodySHA256 = "6eb5c1d81fe11d352256dd12961833a121b33ab21700e1db45e8af95feca0891"

func TestParseDShowFixture(t *testing.T) {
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
	equalDevices(t, got, want)
}

func TestParseDShowPinnedFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "testdata", "devices", "dshow-n8.1.4.txt"))
	if err != nil {
		t.Fatal(err)
	}
	body := stripLeadingHashLines(raw)
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != dshowPinnedBodySHA256 {
		t.Fatalf("pinned body hash %s", hex.EncodeToString(sum[:]))
	}
	if !bytes.Contains(body, []byte("\r\n")) {
		t.Fatal("pinned body lost CRLF")
	}
	got, err := devices.ParseDShow(string(body))
	if err != nil {
		t.Fatal(err)
	}
	want := []devices.Device{
		{Kind: "dshow", Name: "Example Phone A (Windows Virtual Camera)", Type: "video"},
		{Kind: "dshow", Name: "Example Phone (2b) (Windows Virtual Camera)", Type: "video"},
		{Kind: "dshow", Name: "Headset Microphone (Example Headset 30)", Type: "audio"},
		{Kind: "dshow", Name: "Microphone (2- Example Controller)", Type: "audio"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v", got)
	}
	video, audio := 0, 0
	for i := range want {
		if got[i].Kind != want[i].Kind || got[i].Name != want[i].Name || got[i].Type != want[i].Type {
			t.Fatalf("device %d got %#v want %#v", i, got[i], want[i])
		}
		if got[i].AltName == "" {
			t.Fatalf("device %d missing alternative name", i)
		}
		switch got[i].Type {
		case "video":
			video++
		case "audio":
			audio++
		}
	}
	if video != 2 || audio != 2 {
		t.Fatalf("types video=%d audio=%d in %#v", video, audio, got)
	}
	alts := quotedAltNames(string(body))
	if len(alts) != len(got) {
		t.Fatalf("alt lines %d devices %d", len(alts), len(got))
	}
	for i := range got {
		if got[i].AltName != alts[i] {
			t.Fatalf("alt %d got %q want %q", i, got[i].AltName, alts[i])
		}
	}
	markers := []string{
		"vcamdevapi#0000000000000000000000000000000000000000000000000000000000000001#",
		"vcamdevapi#0000000000000000000000000000000000000000000000000000000000000002#",
		"wave_{00000000-0000-0000-0000-000000000002}",
		"wave_{00000000-0000-0000-0000-000000000003}",
	}
	for i, marker := range markers {
		if !strings.Contains(got[i].AltName, marker) {
			t.Fatalf("alt %d %q missing %s", i, got[i].AltName, marker)
		}
	}
}

func TestParseDShowNames(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []devices.Device
	}{
		{
			name: "utf-8 accented and cjk",
			text: "[in#0 @ 0] \"Caméra Café\" (video)\n" +
				"[in#0 @ 0]   Alternative name \"@device_latin\"\n" +
				"[in#0 @ 0] \"摄像头\" (audio)\n" +
				"[in#0 @ 0]   Alternative name \"@device_cjk\"\n",
			want: []devices.Device{
				{Kind: "dshow", Name: "Caméra Café", AltName: "@device_latin", Type: "video"},
				{Kind: "dshow", Name: "摄像头", AltName: "@device_cjk", Type: "audio"},
			},
		},
		{
			name: "embedded quote",
			text: "[in#0 @ 0] \"Studio \"A\" Camera\" (video)\n" +
				"[in#0 @ 0]   Alternative name \"@device_quote\"\n",
			want: []devices.Device{
				{Kind: "dshow", Name: "Studio \"A\" Camera", AltName: "@device_quote", Type: "video"},
			},
		},
		{
			name: "parentheses inside the name",
			text: "[in#0 @ 0] \"Mic (USB 2.0)\" (audio)\n" +
				"[in#0 @ 0]   Alternative name \"@device_mic\"\n",
			want: []devices.Device{
				{Kind: "dshow", Name: "Mic (USB 2.0)", AltName: "@device_mic", Type: "audio"},
			},
		},
		{
			name: "identical names different alternative names",
			text: "[in#0 @ 0] \"Camera\" (video)\n" +
				"[in#0 @ 0]   Alternative name \"@device_a\"\n" +
				"[in#0 @ 0] \"Camera\" (video)\n" +
				"[in#0 @ 0]   Alternative name \"@device_b\"\n",
			want: []devices.Device{
				{Kind: "dshow", Name: "Camera", AltName: "@device_a", Type: "video"},
				{Kind: "dshow", Name: "Camera", AltName: "@device_b", Type: "video"},
			},
		},
		{
			name: "audio and video and none",
			text: "[in#0 @ 0] \"Combo\" (audio, video)\n" +
				"[in#0 @ 0]   Alternative name \"@device_combo\"\n" +
				"[in#0 @ 0] \"Unused\" (none)\n" +
				"[in#0 @ 0]   Alternative name \"@device_none\"\n",
			want: []devices.Device{
				{Kind: "dshow", Name: "Combo", AltName: "@device_combo", Type: "audio, video"},
				{Kind: "dshow", Name: "Unused", AltName: "@device_none", Type: "none"},
			},
		},
		{
			name: "crlf",
			text: "[in#0 @ 0] \"Caméra\" (video)\r\n" +
				"[in#0 @ 0]   Alternative name \"@device_crlf\"\r\n",
			want: []devices.Device{
				{Kind: "dshow", Name: "Caméra", AltName: "@device_crlf", Type: "video"},
			},
		},
		{
			name: "other quoted line is ignored",
			text: "[in#0 @ 0] \"not a device\"\n" +
				"[in#0 @ 0] \"Camera\" (video)\n" +
				"[in#0 @ 0] \"still not a device\"\n" +
				"[in#0 @ 0]   Alternative name \"@device_ok\"\n",
			want: []devices.Device{
				{Kind: "dshow", Name: "Camera", AltName: "@device_ok", Type: "video"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := devices.ParseDShow(tc.text)
			if err != nil {
				t.Fatal(err)
			}
			equalDevices(t, got, tc.want)
		})
	}
}

func TestParseDShowEmptyAndIncompatible(t *testing.T) {
	for _, text := range []string{"", "\n", "\r\n", "   \n\t"} {
		got, err := devices.ParseDShow(text)
		if err != nil || len(got) != 0 {
			t.Fatalf("%q: got %#v err %v", text, got, err)
		}
	}
	for _, text := range []string{
		"Error opening input file dummy.\n",
		"[in#0 @ 0] \"not a device\"\n",
		"DirectShow video devices\n",
	} {
		got, err := devices.ParseDShow(text)
		if len(got) != 0 {
			t.Fatalf("%q: got %#v", text, got)
		}
		var pe *protocol.Error
		if !errors.As(err, &pe) || pe.Code != protocol.EFFMPEGIncompatible {
			t.Fatalf("%q: err %v", text, err)
		}
	}
}

func equalDevices(t *testing.T, got, want []devices.Device) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("device %d got %#v want %#v", i, got[i], want[i])
		}
	}
}

func wantIncompatible(t *testing.T, err error) {
	t.Helper()
	var pe *protocol.Error
	if !errors.As(err, &pe) || pe.Code != protocol.EFFMPEGIncompatible {
		t.Fatalf("err %v", err)
	}
}

// stripLeadingHashLines drops leading lines whose first non-space byte is #.
// The rest of the file, including CRLF bytes, is returned unchanged.
func stripLeadingHashLines(b []byte) []byte {
	for len(b) > 0 {
		nl := bytes.IndexByte(b, '\n')
		var line, rest []byte
		if nl < 0 {
			line = b
		} else {
			line = b[:nl+1]
			rest = b[nl+1:]
		}
		content := bytes.TrimRight(line, "\r\n")
		if bytes.HasPrefix(bytes.TrimSpace(content), []byte("#")) {
			b = rest
			continue
		}
		break
	}
	return b
}

func quotedAltNames(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		key := "Alternative name"
		i := strings.Index(line, key)
		if i < 0 {
			continue
		}
		rest := line[i+len(key):]
		a := strings.IndexByte(rest, '"')
		b := strings.LastIndexByte(rest, '"')
		if a < 0 || b <= a {
			continue
		}
		out = append(out, rest[a+1:b])
	}
	return out
}

func repoRoot(t testing.TB) string {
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
