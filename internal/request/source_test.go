// SPDX-License-Identifier: MIT

package request_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

func TestParseSourceAcceptsAllowlistedInputs(t *testing.T) {
	cases := []struct {
		in        string
		kind      request.SourceKind
		path      string
		video     string
		audio     string
		device    string
		generator string
	}{
		{in: `file:C:\videos\a.mp4`, kind: request.SourceFile, path: `C:\videos\a.mp4`},
		{in: "file:./clip.mkv", kind: request.SourceFile, path: "./clip.mkv"},
		{in: "dshow:video=USB Capture", kind: request.SourceDShow, video: "USB Capture"},
		{in: "dshow:video=USB Capture:audio=USB Capture Audio", kind: request.SourceDShow, video: "USB Capture", audio: "USB Capture Audio"},
		{in: "v4l2:/dev/video0", kind: request.SourceV4L2, device: "/dev/video0"},
		{in: "lavfi:testsrc", kind: request.SourceLavfi, generator: "testsrc"},
		{in: "lavfi:testsrc2=size=1280x720:rate=30", kind: request.SourceLavfi, generator: "testsrc2"},
		{in: "lavfi:smptebars", kind: request.SourceLavfi, generator: "smptebars"},
		{in: "lavfi:color=black", kind: request.SourceLavfi, generator: "color"},
		{in: "lavfi:color=c=black:s=320x240:r=30", kind: request.SourceLavfi, generator: "color"},
		{in: "lavfi:sine=frequency=1000:sample_rate=48000", kind: request.SourceLavfi, generator: "sine"},
	}
	for _, tc := range cases {
		got, err := request.ParseSource(tc.in)
		if err != nil {
			t.Fatalf("%s: %v", tc.in, err)
		}
		if got.Kind != tc.kind || got.Path != tc.path || got.Video != tc.video || got.Audio != tc.audio || got.Device != tc.device || got.Generator != tc.generator {
			t.Fatalf("%s: %+v", tc.in, got)
		}
	}
}

func TestParseSourceRejectsUnsafeInputs(t *testing.T) {
	cases := []string{
		"",
		"pipe:0",
		"http://example.test/a.mp4",
		"https://example.test/a.mp4",
		"tcp://127.0.0.1:9",
		"udp://127.0.0.1:9",
		"concat:a.mp4|b.mp4",
		"subfile:,a.mp4",
		"rtmp://example.test/live",
		"data:text/plain,hello",
		"-i",
		"file:-hidden.mp4",
		"file:foo\nbar.mp4",
		"file:foo\x00bar.mp4",
		"file:",
		"file:http://example.test/a.mp4",
		"lavfi:movie=file.mp4",
		"lavfi:testsrc,scale=2:2",
		"lavfi:testsrc;nullsrc",
		"lavfi:testsrc=rate=0",
		"lavfi:testsrc=rate=1000",
		"lavfi:sine=frequency=999999",
		"dshow:video=-evil",
		"dshow:video=bad\nname",
		"dshow:video=",
		"v4l2:../etc/passwd",
		"v4l2:/tmp/video0",
		"unknown:foo",
	}
	for _, in := range cases {
		_, err := request.ParseSource(in)
		var pe *protocol.Error
		if !errors.As(err, &pe) {
			t.Fatalf("%q: got %v", in, err)
		}
		if pe.Code != protocol.EInputInvalid || protocol.ExitCode(pe.Code) != 2 {
			t.Fatalf("%q: code %s exit %d", in, pe.Code, protocol.ExitCode(pe.Code))
		}
		if strings.Contains(pe.Error(), in) && strings.Contains(in, "\n") {
			t.Fatalf("error leaked a raw newline input: %q", pe.Error())
		}
	}
}
