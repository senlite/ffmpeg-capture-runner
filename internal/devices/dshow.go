// SPDX-License-Identifier: MIT

package devices

import (
	"regexp"
	"strings"
)

// Device is one capture input reported by a device listing.
type Device struct {
	Kind    string
	Name    string
	AltName string
	Type    string
}

var (
	dshowAlt  = regexp.MustCompile(`Alternative name "([^"]*)"`)
	dshowName = regexp.MustCompile(`"([^"]+)"`)
)

// ParseDShow reads ffmpeg's dshow device listing.
func ParseDShow(text string) ([]Device, error) {
	var out []Device
	kind := ""
	for _, line := range strings.Split(text, "\n") {
		lower := strings.ToLower(line)
		switch {
		case strings.Contains(lower, "video devices"):
			kind = "video"
		case strings.Contains(lower, "audio devices"):
			kind = "audio"
		default:
			if kind == "" {
				continue
			}
			if match := dshowAlt.FindStringSubmatch(line); match != nil {
				if len(out) > 0 {
					out[len(out)-1].AltName = match[1]
				}
				continue
			}
			if match := dshowName.FindStringSubmatch(line); match != nil {
				out = append(out, Device{Kind: "dshow", Name: match[1], Type: kind})
			}
		}
	}
	return out, nil
}
