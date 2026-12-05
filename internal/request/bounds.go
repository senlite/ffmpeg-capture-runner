// SPDX-License-Identifier: MIT

package request

import (
	"strconv"
	"strings"
	"time"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// Config holds the tool defaults that a request may override.
type Config struct {
	MinFreeStart    int64
	MinFreeStop     int64
	NoFramesTimeout time.Duration
	KeepSource      bool
	StillFPS        int
}

// Overrides replaces config fields when the pointer is set.
type Overrides struct {
	MinFreeStart    *int64
	MinFreeStop     *int64
	NoFramesTimeout *time.Duration
	KeepSource      *bool
	StillFPS        *int
}

// DefaultConfig returns the documented recording defaults.
func DefaultConfig() Config {
	return Config{
		MinFreeStart:    10 * 1024 * 1024 * 1024,
		MinFreeStop:     2 * 1024 * 1024 * 1024,
		NoFramesTimeout: 5 * time.Second,
		KeepSource:      false,
		StillFPS:        5,
	}
}

// ApplyOverrides copies base and applies the fields that were set.
func ApplyOverrides(base Config, over Overrides) (Config, error) {
	cfg := base
	if over.MinFreeStart != nil {
		if *over.MinFreeStart < 0 {
			return Config{}, optionErr("min free start is negative")
		}
		cfg.MinFreeStart = *over.MinFreeStart
	}
	if over.MinFreeStop != nil {
		if *over.MinFreeStop < 0 {
			return Config{}, optionErr("min free stop is negative")
		}
		cfg.MinFreeStop = *over.MinFreeStop
	}
	if over.NoFramesTimeout != nil {
		if err := ValidateNoFramesTimeout(*over.NoFramesTimeout); err != nil {
			return Config{}, err
		}
		cfg.NoFramesTimeout = *over.NoFramesTimeout
	}
	if over.KeepSource != nil {
		cfg.KeepSource = *over.KeepSource
	}
	if over.StillFPS != nil {
		if err := ValidateStillFPS(*over.StillFPS); err != nil {
			return Config{}, err
		}
		cfg.StillFPS = *over.StillFPS
	}
	return cfg, nil
}

// ParseByteSize parses an integer with a KiB/MiB/GiB or KB/MB/GB suffix.
func ParseByteSize(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	i := 0
	for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0, optionErr("size is not a number")
	}
	n, err := strconv.ParseInt(raw[:i], 10, 64)
	if err != nil {
		return 0, optionErr("size is out of range")
	}
	mul, ok := sizeUnit(raw[i:])
	if !ok {
		return 0, optionErr("size unit is not allowlisted")
	}
	return n * mul, nil
}

// ParseDuration accepts a Go duration from 1s to 12h.
func ParseDuration(raw string) (time.Duration, error) {
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, optionErr("duration is not a duration")
	}
	if d < time.Second || d > 12*time.Hour {
		return 0, optionErr("duration is outside 1s to 12h")
	}
	return d, nil
}

// ParseTimestamp parses HH:MM:SS or HH:MM:SS.mmm.
func ParseTimestamp(raw string) (time.Duration, error) {
	parts := strings.Split(raw, ":")
	if len(parts) != 3 {
		return 0, optionErr("timestamp must be HH:MM:SS")
	}
	hour, errH := strconv.Atoi(parts[0])
	min, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || hour < 0 || min < 0 || min > 59 {
		return 0, optionErr("timestamp is not a clock time")
	}
	secText := parts[2]
	ms := 0
	if whole, frac, ok := strings.Cut(secText, "."); ok {
		secText = whole
		if frac == "" || len(frac) > 3 {
			return 0, optionErr("timestamp fraction is not milliseconds")
		}
		for len(frac) < 3 {
			frac += "0"
		}
		var err error
		ms, err = strconv.Atoi(frac)
		if err != nil {
			return 0, optionErr("timestamp fraction is not milliseconds")
		}
	}
	sec, err := strconv.Atoi(secText)
	if err != nil || sec < 0 || sec > 59 {
		return 0, optionErr("timestamp seconds are out of range")
	}
	return time.Duration(hour)*time.Hour + time.Duration(min)*time.Minute + time.Duration(sec)*time.Second + time.Duration(ms)*time.Millisecond, nil
}

// ValidateStillFPS allows 1 to 10 frames per second.
func ValidateStillFPS(fps int) error {
	if fps < 1 || fps > 10 {
		return optionErr("still fps is outside 1 to 10")
	}
	return nil
}

// ValidateNoFramesTimeout allows 1 to 60 seconds.
func ValidateNoFramesTimeout(d time.Duration) error {
	if d < time.Second || d > 60*time.Second {
		return optionErr("no-frames timeout is outside 1s to 60s")
	}
	return nil
}

// ValidateCRF allows the x264 range 0 to 51.
func ValidateCRF(crf int) error {
	if crf < 0 || crf > 51 {
		return optionErr("crf is outside 0 to 51")
	}
	return nil
}

// ValidateFPS allows 1 to 120 frames per second.
func ValidateFPS(fps int) error {
	if fps < 1 || fps > 120 {
		return optionErr("fps is outside 1 to 120")
	}
	return nil
}

// ParseFrameSize parses WxH.
func ParseFrameSize(raw string) (int, int, error) {
	wText, hText, ok := strings.Cut(raw, "x")
	if !ok {
		return 0, 0, optionErr("size must be WxH")
	}
	w, errW := strconv.Atoi(wText)
	h, errH := strconv.Atoi(hText)
	if errW != nil || errH != nil || w < 16 || h < 16 || w > 7680 || h > 4320 {
		return 0, 0, optionErr("size is outside the allowlisted range")
	}
	return w, h, nil
}

func sizeUnit(unit string) (int64, bool) {
	switch unit {
	case "", "B":
		return 1, true
	case "KB":
		return 1000, true
	case "MB":
		return 1000 * 1000, true
	case "GB":
		return 1000 * 1000 * 1000, true
	case "TB":
		return 1000 * 1000 * 1000 * 1000, true
	case "KiB":
		return 1024, true
	case "MiB":
		return 1024 * 1024, true
	case "GiB":
		return 1024 * 1024 * 1024, true
	case "TiB":
		return 1024 * 1024 * 1024 * 1024, true
	default:
		return 0, false
	}
}

func optionErr(message string) error {
	return &protocol.Error{Code: protocol.EOptionNotAllowed, Message: message}
}
