// SPDX-License-Identifier: MIT

package ffmpeg

import (
	"regexp"
	"strings"
)

// Capabilities is what a caller can rely on from one ffmpeg build.
type Capabilities struct {
	Version      string
	GPL          bool
	License      string
	Build        string
	HasLibx264   bool
	Encoders     []string
	InputFormats []string
}

var (
	versionRE = regexp.MustCompile(`ffmpeg version (\S+)`)
	encoderRE = regexp.MustCompile(`(?m)^ [A-Z.]{6} (\S+)`)
)

// ParseCapabilities reads -version, -encoders and -formats text.
// It does not run ffmpeg.
func ParseCapabilities(versionText, encodersText, formatsText string) Capabilities {
	caps := Capabilities{}
	if m := versionRE.FindStringSubmatch(versionText); len(m) == 2 {
		caps.Version = m[1]
	}
	if strings.Contains(versionText, "--enable-gpl") {
		caps.GPL = true
		caps.License = "GPL"
	}
	if strings.Contains(versionText, "BtbN") {
		caps.Build = "BtbN"
	}
	for _, m := range encoderRE.FindAllStringSubmatch(encodersText, -1) {
		caps.Encoders = append(caps.Encoders, m[1])
		if m[1] == "libx264" {
			caps.HasLibx264 = true
		}
	}
	caps.InputFormats = parseInputFormats(formatsText)
	return caps
}

// parseInputFormats accepts both the two-column listing (`D. lavfi`)
// and the three-column listing (`D d lavfi`).
func parseInputFormats(text string) []string {
	var names []string
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[1] == "=" {
			continue
		}
		flags := fields[0]
		if !strings.Contains(flags, "D") {
			continue
		}
		name := fields[1]
		if flags == "D" && len(fields) >= 3 && len(fields[1]) == 1 {
			name = fields[2]
		}
		names = append(names, name)
	}
	return names
}
