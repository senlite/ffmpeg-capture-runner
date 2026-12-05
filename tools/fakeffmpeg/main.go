// SPDX-License-Identifier: MIT

// Command fakeffmpeg is a test double for the ffmpeg executable.
// Modes are selected with FFCR_FAKE_* environment variables.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Environ(), os.Stdin, os.Stdout, os.Stderr))
}

func run(args, env []string, stdin io.Reader, stdout, stderr io.Writer) int {
	ev := envMap(env)
	if path := ev["FFCR_FAKE_ARGV_LOG"]; path != "" {
		raw, err := json.Marshal(args)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if ev["FFCR_FAKE_HANG"] == "1" {
		block()
	}
	switch {
	case hasArg(args, "-version"):
		io.WriteString(stdout, versionText)
		return exitCode(ev)
	case hasArg(args, "-encoders"):
		if ev["FFCR_FAKE_NO_X264"] == "1" {
			io.WriteString(stdout, encodersNoX264)
		} else {
			io.WriteString(stdout, encodersText)
		}
		return exitCode(ev)
	case hasArg(args, "-formats"):
		io.WriteString(stdout, formatsText)
		return exitCode(ev)
	case hasArg(args, "-list_devices"):
		io.WriteString(stdout, devicesText)
		return exitCode(ev)
	case hasArg(args, "-show_format") || hasArg(args, "-show_streams"):
		if ev["FFCR_FAKE_EXIT"] != "" {
			return exitCode(ev)
		}
		io.WriteString(stdout, probeJSON)
		return 0
	}
	outPath := fileArg(args)
	if ev["FFCR_FAKE_STILL"] == "1" {
		if outPath == "" {
			fmt.Fprintln(stderr, "still output is missing")
			return 1
		}
		w := atoiDefault(ev["FFCR_FAKE_WIDTH"], 2)
		h := atoiDefault(ev["FFCR_FAKE_HEIGHT"], 2)
		if err := writePNG(outPath, w, h); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return exitCode(ev)
	}
	if raw := ev["FFCR_FAKE_ENOSPC_AFTER"]; raw != "" {
		n, _ := strconv.Atoi(raw)
		if outPath != "" && n > 0 {
			_ = os.WriteFile(outPath, bytes.Repeat([]byte{'x'}, n), 0o644)
		}
		io.WriteString(stderr, "No space left on device\n")
		return 1
	}
	if ev["FFCR_FAKE_TRUNCATE"] == "1" && outPath != "" {
		if err := os.WriteFile(outPath, []byte("FAKETRUNC"), 0o644); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}

	tw := &timedWriter{w: stdout}
	width := atoiDefault(ev["FFCR_FAKE_WIDTH"], 2)
	height := atoiDefault(ev["FFCR_FAKE_HEIGHT"], 2)
	fps := atoiDefault(ev["FFCR_FAKE_FPS"], 10)
	if n := atoiDefault(ev["FFCR_FAKE_DEVICE_LOST_AFTER"], 0); n > 0 {
		writeFrames(tw, n, width, height, fps, "frame")
		io.WriteString(stderr, "[dshow @ 0] Could not RenderStream to complete frame.\n[dshow @ 0] I/O error: device lost\n")
		block()
	}
	if n := atoiDefault(ev["FFCR_FAKE_BLACK_FRAMES"], 0); n > 0 {
		writeFrames(tw, n, width, height, fps, "black")
		writeBlockLog(ev, tw.max)
		return exitCode(ev)
	}
	if n := atoiDefault(ev["FFCR_FAKE_NOSIGNAL_FRAMES"], 0); n > 0 {
		writeFrames(tw, n, width, height, fps, "nosignal")
		writeBlockLog(ev, tw.max)
		return exitCode(ev)
	}
	if n := atoiDefault(ev["FFCR_FAKE_PPM_FRAMES"], 0); n > 0 {
		writeFrames(tw, n, width, height, fps, "frame")
		writeBlockLog(ev, tw.max)
		return exitCode(ev)
	}
	writeBlockLog(ev, tw.max)
	if ev["FFCR_FAKE_EXIT"] != "" && ev["FFCR_FAKE_IGNORE_Q"] != "1" {
		return exitCode(ev)
	}
	if ev["FFCR_FAKE_IGNORE_Q"] == "1" {
		_, _ = io.Copy(io.Discard, stdin)
		block()
	}
	buf := make([]byte, 256)
	var got []byte
	for {
		n, err := stdin.Read(buf)
		got = append(got, buf[:n]...)
		if bytes.Contains(got, []byte("q")) {
			return exitCode(ev)
		}
		if err != nil {
			return exitCode(ev)
		}
	}
}

func writePNG(path string, width, height int) error {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func writeFrames(w io.Writer, count, width, height, fps int, kind string) {
	for i := 0; i < count; i++ {
		pts := 0.0
		if fps > 0 {
			pts = float64(i) / float64(fps)
		}
		var comment string
		switch kind {
		case "black":
			comment = fmt.Sprintf("# black\n# frame %d pts %.3f", i, pts)
		case "nosignal":
			comment = fmt.Sprintf("# no-signal\n# frame %d pts %.3f", i, pts)
		default:
			comment = fmt.Sprintf("# frame %d pts %.3f", i, pts)
		}
		fmt.Fprintf(w, "P6\n%s\n%d %d\n255\n", comment, width, height)
		pix := make([]byte, width*height*3)
		if kind == "nosignal" {
			for j := range pix {
				pix[j] = 40
			}
		}
		_, _ = w.Write(pix)
		if fps > 0 && fps < 1000 {
			time.Sleep(time.Second / time.Duration(fps))
		}
	}
}

func writeBlockLog(ev map[string]string, max time.Duration) {
	path := ev["FFCR_FAKE_BLOCK_LOG"]
	if path == "" {
		return
	}
	ms := max.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	_ = os.WriteFile(path, []byte(fmt.Sprintf("max_block_ms=%d\n", ms)), 0o644)
}

func fileArg(args []string) string {
	for _, arg := range args {
		if strings.HasPrefix(arg, "file:") {
			return strings.TrimPrefix(arg, "file:")
		}
	}
	return ""
}

func hasArg(args []string, want string) bool {
	for _, arg := range args {
		if arg == want {
			return true
		}
	}
	return false
}

func exitCode(ev map[string]string) int {
	if ev["FFCR_FAKE_EXIT"] == "" {
		return 0
	}
	n, err := strconv.Atoi(ev["FFCR_FAKE_EXIT"])
	if err != nil {
		return 1
	}
	return n
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func envMap(env []string) map[string]string {
	out := make(map[string]string, len(env))
	for _, item := range env {
		key, val, ok := strings.Cut(item, "=")
		if ok {
			out[key] = val
		}
	}
	return out
}

func block() {
	<-make(chan struct{})
}

type timedWriter struct {
	w   io.Writer
	max time.Duration
}

func (t *timedWriter) Write(p []byte) (int, error) {
	start := time.Now()
	n, err := t.w.Write(p)
	if d := time.Since(start); d > t.max {
		t.max = d
	}
	return n, err
}

const versionText = "ffmpeg version n8.1.4-fake Copyright (c) 2000-2026 the FFmpeg developers\n" +
	"configuration: --enable-gpl --enable-version3 --enable-libx264\n"

const encodersText = " V..... libx264              libx264 H.264 / AVC / MPEG-4 AVC / MPEG-4 part 10\n" +
	" V..... mpeg4                MPEG-4 part 2\n" +
	" V..... png                  PNG (Portable Network Graphics) image\n" +
	" V..... mjpeg                Motion JPEG\n"

const encodersNoX264 = " V..... mpeg4                MPEG-4 part 2\n" +
	" V..... png                  PNG (Portable Network Graphics) image\n" +
	" V..... mjpeg                Motion JPEG\n"

const formatsText = "File formats:\n" +
	" D  lavfi            Libavfilter virtual input device\n" +
	" D  dshow            DirectShow capture\n" +
	" D  v4l2             Video4Linux2\n"

const probeJSON = `{"format":{"duration":"5.000000","format_name":"mp4"},"streams":[{"codec_type":"video","codec_name":"h264","width":320,"height":240}]}` + "\n"

const devicesText = "[dshow @ 0] DirectShow video devices\n" +
	"[dshow @ 0]  \"USB Capture\"\n" +
	"[dshow @ 0]     Alternative name \"usb-capture\"\n" +
	"[dshow @ 0] DirectShow audio devices\n" +
	"[dshow @ 0]  \"USB Capture Audio\"\n"
