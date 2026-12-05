// SPDX-License-Identifier: MIT

package request_test

import (
	"errors"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

func TestInjectionCorpusNeverSpawns(t *testing.T) {
	corpus := []string{
		"pipe:0",
		"http://example.test/a.mp4",
		"tcp://127.0.0.1:80",
		"udp://127.0.0.1:80",
		"concat:a.mp4|b.mp4",
		"subfile:,a.mp4",
		"rtmp://example.test/live",
		"data:text/plain,hello",
		"lavfi:movie=clip.mp4",
		"lavfi:testsrc,nullsrc",
		"lavfi:geq=lum=1",
		"dshow:video=-hidden",
		"file:-out.mp4",
		"file:foo\nbar.mp4",
		"file:foo\x00bar.mp4",
		"file:http://example.test/a.mp4",
		"-filter_complex",
		"v4l2:not-a-device",
	}
	for _, in := range corpus {
		spawned := false
		err := request.AcceptSource(in, func() { spawned = true })
		var pe *protocol.Error
		if !errors.As(err, &pe) || protocol.ExitCode(pe.Code) != 2 || spawned {
			t.Fatalf("%q: err=%v spawned=%v", in, err, spawned)
		}
	}
	spawned := false
	if err := request.AcceptSource("lavfi:testsrc", func() { spawned = true }); err != nil || !spawned {
		t.Fatalf("allowlisted source: err=%v spawned=%v", err, spawned)
	}
}

func FuzzParseSource(f *testing.F) {
	f.Add("lavfi:testsrc")
	f.Add(`file:C:\a.mp4`)
	f.Add("pipe:0")
	f.Add("dshow:video=USB Capture")
	f.Add("v4l2:/dev/video0")
	f.Fuzz(func(t *testing.T, raw string) {
		_, _ = request.ParseSource(raw)
	})
}

func FuzzOutputShape(f *testing.F) {
	f.Add(`C:\out\a.mp4`)
	f.Add("pipe:0")
	f.Add("-clip.mp4")
	f.Fuzz(func(t *testing.T, raw string) {
		_ = request.OutputShapeError(raw, request.OutputVideo)
		_ = request.OutputShapeError(raw, request.OutputStill)
	})
}
