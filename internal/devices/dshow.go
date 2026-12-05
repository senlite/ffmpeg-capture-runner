// SPDX-License-Identifier: MIT

package devices

import (
	"strings"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// Device is one capture input reported by a device listing.
type Device struct {
	Kind    string
	Name    string
	AltName string
	Type    string
}

// ParseDShow reads an ffmpeg dshow device listing.
//
// The pinned build prints one device per line. After a bracketed log prefix
// the line holds a quoted name, a space, and a trailing type in parentheses:
// (video), (audio), (audio, video) or (none). The name starts at the first
// quote after that prefix and ends at the last quote that is followed by " (".
// An "Alternative name" line attaches to the device immediately before it.
// Any other quoted line is ignored.
//
// A heading-style listing (a "video devices" or "audio devices" line, then a
// quoted name) is still accepted. Empty input is an empty list. Non-empty
// input that yields no devices returns E_FFMPEG_INCOMPATIBLE.
func ParseDShow(text string) ([]Device, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	var out []Device
	legacyKind := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if name, typ, ok := dshowDeviceLine(line); ok {
			out = append(out, Device{Kind: "dshow", Name: name, Type: typ})
			continue
		}
		if alt, ok := dshowAltName(line); ok {
			if len(out) > 0 {
				out[len(out)-1].AltName = alt
			}
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.Contains(lower, "video devices"):
			legacyKind = "video"
			continue
		case strings.Contains(lower, "audio devices"):
			legacyKind = "audio"
			continue
		}
		if legacyKind == "" || strings.Contains(line, "Alternative name") {
			continue
		}
		if name, ok := dshowLegacyName(line); ok {
			out = append(out, Device{Kind: "dshow", Name: name, Type: legacyKind})
		}
	}
	if len(out) == 0 {
		return nil, &protocol.Error{
			Code:    protocol.EFFMPEGIncompatible,
			Message: "device listing did not contain any devices",
		}
	}
	return out, nil
}

// dshowDeviceLine matches a pinned device line. The type is the trailing
// parenthesised group; the name keeps quotes and parentheses that sit before it.
func dshowDeviceLine(line string) (string, string, bool) {
	rest := strings.TrimSpace(line)
	if !strings.HasPrefix(rest, "[") {
		return "", "", false
	}
	end := strings.IndexByte(rest, ']')
	if end < 0 {
		return "", "", false
	}
	payload := rest[end+1:]
	first := strings.IndexByte(payload, '"')
	marker := strings.LastIndex(payload, `" (`)
	if first < 0 || marker <= first {
		return "", "", false
	}
	name := payload[first+1 : marker]
	if strings.TrimSpace(name) == "" {
		return "", "", false
	}
	tail := payload[marker+len(`" (`):]
	close := strings.IndexByte(tail, ')')
	if close <= 0 {
		return "", "", false
	}
	if strings.TrimSpace(tail[close+1:]) != "" {
		return "", "", false
	}
	typ := tail[:close]
	if typ == "" || strings.TrimSpace(typ) != typ {
		return "", "", false
	}
	return name, typ, true
}

func dshowAltName(line string) (string, bool) {
	const key = "Alternative name"
	i := strings.Index(line, key)
	if i < 0 {
		return "", false
	}
	rest := line[i+len(key):]
	first := strings.IndexByte(rest, '"')
	last := strings.LastIndexByte(rest, '"')
	if first < 0 || last <= first {
		return "", false
	}
	return rest[first+1 : last], true
}

func dshowLegacyName(line string) (string, bool) {
	first := strings.IndexByte(line, '"')
	last := strings.LastIndexByte(line, '"')
	if first < 0 || last <= first {
		return "", false
	}
	name := line[first+1 : last]
	if strings.TrimSpace(name) == "" {
		return "", false
	}
	return name, true
}
