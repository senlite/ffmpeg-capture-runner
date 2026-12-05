// SPDX-License-Identifier: MIT

package request

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// SourceKind is the allowlisted family of an input.
type SourceKind string

const (
	SourceFile  SourceKind = "file"
	SourceDShow SourceKind = "dshow"
	SourceV4L2  SourceKind = "v4l2"
	SourceLavfi SourceKind = "lavfi"
)

// Source is a parsed, allowlisted input.
type Source struct {
	Kind      SourceKind
	Raw       string
	Path      string
	Video     string
	Audio     string
	Device    string
	Generator string
}

// AcceptSource parses raw and calls spawn only when the source is allowlisted.
func AcceptSource(raw string, spawn func()) error {
	if _, err := ParseSource(raw); err != nil {
		return err
	}
	if spawn != nil {
		spawn()
	}
	return nil
}

// ParseSource accepts file, dshow, v4l2 and allowlisted lavfi inputs.
func ParseSource(raw string) (Source, error) {
	if raw == "" || strings.ContainsAny(raw, "\n\r\x00") || strings.HasPrefix(raw, "-") {
		return Source{}, invalid()
	}
	kind, rest, ok := strings.Cut(raw, ":")
	if !ok || rest == "" {
		return Source{}, invalid()
	}
	switch SourceKind(kind) {
	case SourceFile:
		return parseFile(raw, rest)
	case SourceDShow:
		return parseDShow(raw, rest)
	case SourceV4L2:
		return parseV4L2(raw, rest)
	case SourceLavfi:
		return parseLavfi(raw, rest)
	default:
		return Source{}, invalid()
	}
}

func parseFile(raw, path string) (Source, error) {
	if path == "" || strings.HasPrefix(path, "-") || strings.Contains(path, "://") {
		return Source{}, invalid()
	}
	lower := strings.ToLower(path)
	for _, prefix := range []string{"pipe:", "http:", "https:", "tcp:", "udp:", "concat:", "subfile:", "rtmp:", "rtsp:", "data:"} {
		if strings.HasPrefix(lower, prefix) {
			return Source{}, invalid()
		}
	}
	return Source{Kind: SourceFile, Raw: raw, Path: path}, nil
}

func parseDShow(raw, rest string) (Source, error) {
	videoPart, audio, hasAudio := strings.Cut(rest, ":audio=")
	if !strings.HasPrefix(videoPart, "video=") {
		return Source{}, invalid()
	}
	video := strings.TrimPrefix(videoPart, "video=")
	if !deviceNameOK(video) {
		return Source{}, invalid()
	}
	if hasAudio && !deviceNameOK(audio) {
		return Source{}, invalid()
	}
	return Source{Kind: SourceDShow, Raw: raw, Video: video, Audio: audio}, nil
}

func parseV4L2(raw, device string) (Source, error) {
	if !v4l2Device.MatchString(device) {
		return Source{}, invalid()
	}
	return Source{Kind: SourceV4L2, Raw: raw, Device: device}, nil
}

func parseLavfi(raw, spec string) (Source, error) {
	if strings.ContainsAny(spec, ";,[]'\"\\") {
		return Source{}, invalid()
	}
	name, rest, hasEq := strings.Cut(spec, "=")
	switch name {
	case "testsrc", "testsrc2", "smptebars", "color", "sine":
	default:
		return Source{}, invalid()
	}
	src := Source{Kind: SourceLavfi, Raw: raw, Generator: name}
	if !hasEq || rest == "" {
		if hasEq {
			return Source{}, invalid()
		}
		return src, nil
	}
	if name == "color" && rest == "black" {
		return src, nil
	}
	for _, part := range strings.Split(rest, ":") {
		key, val, ok := strings.Cut(part, "=")
		if !ok || !lavfiParamOK(name, key, val) {
			return Source{}, invalid()
		}
	}
	return src, nil
}

func deviceNameOK(name string) bool {
	if name == "" || strings.HasPrefix(name, "-") {
		return false
	}
	if strings.ContainsAny(name, "\n\r\x00") {
		return false
	}
	return true
}

func lavfiParamOK(generator, key, val string) bool {
	switch key {
	case "size", "s":
		return sizeOK(val)
	case "rate", "r":
		return intIn(val, 1, 120)
	case "frequency", "f":
		return generator == "sine" && intIn(val, 1, 20000)
	case "sample_rate":
		return generator == "sine" && intIn(val, 8000, 96000)
	case "duration", "d", "n":
		return intIn(val, 1, 100000)
	case "c", "color":
		return generator == "color" && val == "black"
	default:
		return false
	}
}

func sizeOK(val string) bool {
	w, h, ok := strings.Cut(val, "x")
	if !ok {
		return false
	}
	return intIn(w, 16, 3840) && intIn(h, 16, 2160)
}

func intIn(val string, min, max int) bool {
	n, err := strconv.Atoi(val)
	if err != nil {
		return false
	}
	return n >= min && n <= max
}

func invalid() error {
	return &protocol.Error{Code: protocol.EInputInvalid, Message: "input is not an allowlisted source"}
}

var v4l2Device = regexp.MustCompile(`^/dev/video[0-9]+$`)
