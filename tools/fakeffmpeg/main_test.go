// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

var fakeExe string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fakeffmpeg-build")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	fakeExe = filepath.Join(dir, "fakeffmpeg.exe")
	_, file, _, _ := runtime.Caller(0)
	cmd := exec.Command("go", "build", "-o", fakeExe, ".")
	cmd.Dir = filepath.Dir(file)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		panic(string(out) + err.Error())
	}
	os.Exit(m.Run())
}

func TestFakeLogsArgv(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "argv.log")
	args := []string{"-hide_banner", "-i", "lavfi:testsrc2"}
	code, _, _ := runFake(t, args, []string{"FFCR_FAKE_EXIT=0", "FFCR_FAKE_ARGV_LOG=" + logPath}, nil, time.Second)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	body, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("argv log %q: %v", body, err)
	}
	if strings.Join(got, "\x00") != strings.Join(args, "\x00") {
		t.Fatalf("argv = %#v", got)
	}
}

func TestFakeExitCode(t *testing.T) {
	code, _, _ := runFake(t, nil, []string{"FFCR_FAKE_EXIT=7"}, nil, time.Second)
	if code != 7 {
		t.Fatalf("exit %d", code)
	}
}

func TestFakeVersionAndEncodersAndDevices(t *testing.T) {
	_, stdout, _ := runFake(t, []string{"-version"}, nil, nil, time.Second)
	if !bytes.Contains(stdout, []byte("ffmpeg version")) || !bytes.Contains(stdout, []byte("--enable-gpl")) {
		t.Fatalf("version text:\n%s", stdout)
	}
	_, enc, _ := runFake(t, []string{"-encoders"}, nil, nil, time.Second)
	if !bytes.Contains(enc, []byte("libx264")) || !bytes.Contains(enc, []byte("mpeg4")) {
		t.Fatalf("encoders:\n%s", enc)
	}
	_, nox, _ := runFake(t, []string{"-encoders"}, []string{"FFCR_FAKE_NO_X264=1"}, nil, time.Second)
	if bytes.Contains(nox, []byte("libx264")) || !bytes.Contains(nox, []byte("mpeg4")) {
		t.Fatalf("encoders without x264:\n%s", nox)
	}
	_, devices, _ := runFake(t, []string{"-list_devices", "true", "-f", "dshow"}, nil, nil, time.Second)
	if !bytes.Contains(devices, []byte("USB Capture")) {
		t.Fatalf("devices:\n%s", devices)
	}
}

func TestFakeQuitsOnQUnlessIgnored(t *testing.T) {
	code, _, _ := runFake(t, []string{"-i", "lavfi:testsrc"}, nil, []byte("q\n"), time.Second)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	cmd := startFake(t, []string{"-i", "lavfi:testsrc"}, []string{"FFCR_FAKE_IGNORE_Q=1"})
	if _, err := cmd.stdin.Write([]byte("q\n")); err != nil {
		t.Fatal(err)
	}
	if err := waitCmd(cmd.cmd, 300*time.Millisecond); err == nil {
		t.Fatal("process exited after q while ignore is set")
	}
	_ = cmd.cmd.Process.Kill()
}

func TestFakeHang(t *testing.T) {
	cmd := startFake(t, []string{"-i", "lavfi:color"}, []string{"FFCR_FAKE_HANG=1"})
	if _, err := cmd.stdin.Write([]byte("q\n")); err != nil {
		t.Fatal(err)
	}
	if err := waitCmd(cmd.cmd, 300*time.Millisecond); err == nil {
		t.Fatal("hang mode exited")
	}
	_ = cmd.cmd.Process.Kill()
}

func TestFakeWritesTruncatedOutput(t *testing.T) {
	out := filepath.Join(t.TempDir(), "clip.mkv")
	code, _, _ := runFake(t, []string{"-f", "matroska", "file:" + out}, []string{"FFCR_FAKE_TRUNCATE=1", "FFCR_FAKE_EXIT=0"}, nil, time.Second)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "FAKETRUNC" {
		t.Fatalf("truncated body = %q", body)
	}
}

func TestFakeProbeJSON(t *testing.T) {
	code, stdout, stderr := runFake(t, []string{"-show_format", "-show_streams", "-of", "json", "file:clip.mp4"}, nil, nil, time.Second)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	var doc struct {
		Format struct {
			Duration   string `json:"duration"`
			FormatName string `json:"format_name"`
		} `json:"format"`
		Streams []struct {
			CodecName string `json:"codec_name"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(stdout, &doc); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	if doc.Format.Duration != "5.000000" || doc.Format.FormatName != "mp4" {
		t.Fatalf("format %+v", doc.Format)
	}
	if len(doc.Streams) != 1 || doc.Streams[0].CodecName != "h264" || doc.Streams[0].Width != 320 || doc.Streams[0].Height != 240 {
		t.Fatalf("streams %+v", doc.Streams)
	}
}

func TestFakeWritesPNGStill(t *testing.T) {
	out := filepath.Join(t.TempDir(), "frame.png")
	code, _, stderr := runFake(t, []string{"-frames:v", "1", "file:" + out}, []string{
		"FFCR_FAKE_STILL=1",
		"FFCR_FAKE_WIDTH=8",
		"FFCR_FAKE_HEIGHT=6",
		"FFCR_FAKE_EXIT=0",
	}, nil, time.Second)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 8 || cfg.Height != 6 {
		t.Fatalf("png size %dx%d", cfg.Width, cfg.Height)
	}
}

func TestFakeEmitsPPMFrames(t *testing.T) {
	_, stdout, _ := runFake(t, nil, []string{"FFCR_FAKE_PPM_FRAMES=2", "FFCR_FAKE_FPS=100", "FFCR_FAKE_WIDTH=2", "FFCR_FAKE_HEIGHT=2"}, nil, time.Second)
	if !bytes.Contains(stdout, []byte("# frame 0 pts 0.000")) || !bytes.Contains(stdout, []byte("# frame 1 pts 0.010")) {
		t.Fatalf("ppm headers:\n%s", stdout)
	}
	if bytes.Count(stdout, []byte("P6\n")) != 2 {
		t.Fatalf("frame count header:\n%s", stdout)
	}
}

func TestFakeDeviceLostThenStall(t *testing.T) {
	cmd := startFake(t, nil, []string{"FFCR_FAKE_DEVICE_LOST_AFTER=1", "FFCR_FAKE_FPS=100", "FFCR_FAKE_WIDTH=2", "FFCR_FAKE_HEIGHT=2"})
	deadline := time.Now().Add(time.Second)
	var errText string
	for time.Now().Before(deadline) {
		errText = cmd.stderr.String()
		if strings.Contains(strings.ToLower(errText), "device lost") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(strings.ToLower(errText), "device lost") {
		t.Fatalf("stderr = %s", errText)
	}
	if err := waitCmd(cmd.cmd, 200*time.Millisecond); err == nil {
		t.Fatal("process exited after device lost instead of stalling")
	}
	_ = cmd.cmd.Process.Kill()
}

func TestFakeBlackAndNoSignalFrames(t *testing.T) {
	_, black, _ := runFake(t, nil, []string{"FFCR_FAKE_BLACK_FRAMES=1", "FFCR_FAKE_FPS=100", "FFCR_FAKE_WIDTH=2", "FFCR_FAKE_HEIGHT=2"}, nil, time.Second)
	if !bytes.Contains(black, []byte("# black")) {
		t.Fatalf("black header:\n%s", black)
	}
	pix := ppmPixels(t, black)
	for _, b := range pix {
		if b != 0 {
			t.Fatalf("black pixel %d", b)
		}
	}
	_, nosig, _ := runFake(t, nil, []string{"FFCR_FAKE_NOSIGNAL_FRAMES=1", "FFCR_FAKE_FPS=100", "FFCR_FAKE_WIDTH=2", "FFCR_FAKE_HEIGHT=2"}, nil, time.Second)
	if !bytes.Contains(nosig, []byte("# no-signal")) {
		t.Fatalf("no-signal header:\n%s", nosig)
	}
}

func TestFakeENOSPC(t *testing.T) {
	out := filepath.Join(t.TempDir(), "clip.mkv")
	code, _, stderr := runFake(t, []string{"file:" + out}, []string{"FFCR_FAKE_ENOSPC_AFTER=4"}, nil, time.Second)
	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	if !bytes.Contains(stderr, []byte("No space left on device")) {
		t.Fatalf("stderr = %s", stderr)
	}
	info, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 4 {
		t.Fatalf("size = %d", info.Size())
	}
}

func TestFakeReportsStdoutBlockTime(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "block.log")
	runFake(t, nil, []string{"FFCR_FAKE_PPM_FRAMES=1", "FFCR_FAKE_FPS=100", "FFCR_FAKE_WIDTH=2", "FFCR_FAKE_HEIGHT=2", "FFCR_FAKE_BLOCK_LOG=" + logPath}, nil, time.Second)
	body, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`max_block_ms=\d+`).Match(body) {
		t.Fatalf("block log = %q", body)
	}
}

type running struct {
	cmd    *exec.Cmd
	stdin  interface{ Write([]byte) (int, error) }
	stderr *lockedBuf
}

func startFake(t *testing.T, args, env []string) *running {
	t.Helper()
	cmd := exec.Command(fakeExe, args...)
	cmd.Env = append(os.Environ(), env...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr := newLockedBuf()
	cmd.Stderr = stderr
	cmd.Stdout = newLockedBuf()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	})
	return &running{cmd: cmd, stdin: stdin, stderr: stderr}
}

func runFake(t *testing.T, args, env []string, stdin []byte, timeout time.Duration) (int, []byte, []byte) {
	t.Helper()
	cmd := exec.Command(fakeExe, args...)
	cmd.Env = append(os.Environ(), env...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		code := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		return code, stdout.Bytes(), stderr.Bytes()
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		t.Fatal("timed out")
		return -1, nil, nil
	}
}

func waitCmd(cmd *exec.Cmd, d time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(d):
		return errTimeout
	}
}

var errTimeout = timeoutError{}

type timeoutError struct{}

func (timeoutError) Error() string { return "timeout" }

type lockedBuf struct {
	mu  chan struct{}
	buf bytes.Buffer
}

func newLockedBuf() *lockedBuf {
	mu := make(chan struct{}, 1)
	mu <- struct{}{}
	return &lockedBuf{mu: mu}
}

func (b *lockedBuf) Write(p []byte) (int, error) {
	<-b.mu
	defer func() { b.mu <- struct{}{} }()
	return b.buf.Write(p)
}

func (b *lockedBuf) String() string {
	<-b.mu
	defer func() { b.mu <- struct{}{} }()
	return b.buf.String()
}

func ppmPixels(t *testing.T, raw []byte) []byte {
	t.Helper()
	marker := []byte("\n255\n")
	i := bytes.Index(raw, marker)
	if i < 0 {
		t.Fatalf("no ppm raster in %q", raw)
	}
	return raw[i+len(marker):]
}
