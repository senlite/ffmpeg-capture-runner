// SPDX-License-Identifier: MIT

package request_test

import (
	"testing"
	"time"

	"github.com/senlite/ffmpeg-capture-runner/internal/request"
)

func TestParseByteSize(t *testing.T) {
	cases := map[string]int64{
		"10GiB": 10 * 1024 * 1024 * 1024,
		"2GiB":  2 * 1024 * 1024 * 1024,
		"32MiB": 32 * 1024 * 1024,
		"500MB": 500 * 1000 * 1000,
	}
	for raw, want := range cases {
		got, err := request.ParseByteSize(raw)
		if err != nil || got != want {
			t.Fatalf("%s: got %d err %v", raw, got, err)
		}
	}
	if _, err := request.ParseByteSize("nope"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestDurationAndTimestampBounds(t *testing.T) {
	if got, err := request.ParseDuration("30s"); err != nil || got != 30*time.Second {
		t.Fatalf("30s: %v %v", got, err)
	}
	if _, err := request.ParseDuration("1s"); err != nil {
		t.Fatal(err)
	}
	if _, err := request.ParseDuration("12h"); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"0s", "500ms", "13h"} {
		if _, err := request.ParseDuration(raw); err == nil {
			t.Fatalf("%s should fail", raw)
		}
	}
	if got, err := request.ParseTimestamp("00:00:02"); err != nil || got != 2*time.Second {
		t.Fatalf("timestamp: %v %v", got, err)
	}
	want := 12*time.Minute + 500*time.Millisecond
	if got, err := request.ParseTimestamp("00:12:00.500"); err != nil || got != want {
		t.Fatalf("timestamp ms: %v %v", got, err)
	}
}

func TestNumericBounds(t *testing.T) {
	if err := request.ValidateStillFPS(1); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateStillFPS(10); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateStillFPS(0); err == nil {
		t.Fatal("fps 0")
	}
	if err := request.ValidateStillFPS(11); err == nil {
		t.Fatal("fps 11")
	}
	if err := request.ValidateNoFramesTimeout(time.Second); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateNoFramesTimeout(60 * time.Second); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateNoFramesTimeout(61 * time.Second); err == nil {
		t.Fatal("timeout 61s")
	}
	if err := request.ValidateCRF(0); err != nil || request.ValidateCRF(51) != nil {
		t.Fatal("crf ends")
	}
	if err := request.ValidateCRF(-1); err == nil {
		t.Fatal("crf -1")
	}
	if err := request.ValidateFPS(30); err != nil {
		t.Fatal(err)
	}
	if err := request.ValidateFPS(0); err == nil {
		t.Fatal("fps 0")
	}
	w, h, err := request.ParseFrameSize("1920x1080")
	if err != nil || w != 1920 || h != 1080 {
		t.Fatalf("size: %d %d %v", w, h, err)
	}
	if _, _, err := request.ParseFrameSize("1920"); err == nil {
		t.Fatal("bad size")
	}
}

func TestConfigDefaultsAreOverridable(t *testing.T) {
	cfg := request.DefaultConfig()
	if cfg.MinFreeStart != 10*1024*1024*1024 || cfg.MinFreeStop != 2*1024*1024*1024 {
		t.Fatalf("defaults %+v", cfg)
	}
	if cfg.NoFramesTimeout != 5*time.Second || cfg.KeepSource || cfg.StillFPS != 5 {
		t.Fatalf("defaults %+v", cfg)
	}
	start := int64(5 * 1024 * 1024 * 1024)
	keep := true
	fps := 2
	timeout := 2 * time.Second
	got, err := request.ApplyOverrides(cfg, request.Overrides{
		MinFreeStart:    &start,
		KeepSource:      &keep,
		StillFPS:        &fps,
		NoFramesTimeout: &timeout,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.MinFreeStart != start || got.MinFreeStop != cfg.MinFreeStop || !got.KeepSource || got.StillFPS != 2 || got.NoFramesTimeout != timeout {
		t.Fatalf("override %+v", got)
	}
	bad := 11
	if _, err := request.ApplyOverrides(cfg, request.Overrides{StillFPS: &bad}); err == nil {
		t.Fatal("expected still fps override to fail")
	}
}
