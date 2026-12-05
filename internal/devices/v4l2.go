// SPDX-License-Identifier: MIT

package devices

import (
	"strings"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// ParseV4L2 reads a canned v4l2 device listing.
//
// A name line sets the friendly name. A /dev/videoN line adds that node.
// A /dev/videoN line marked "(metadata)" is skipped. Any other /dev line,
// including /dev/media*, is ignored and does not change the name used for
// the next node. Live enumeration is separate and reads /dev and sysfs
// directly, with no v4l2-ctl dependency.
//
// Empty input is an empty list. Non-empty input that yields no devices
// returns E_FFMPEG_INCOMPATIBLE.
func ParseV4L2(text string) ([]Device, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	var out []Device
	name := ""
	for _, line := range strings.Split(text, "\n") {
		trim := strings.TrimSpace(strings.TrimRight(line, "\r"))
		if trim == "" {
			continue
		}
		if node, meta, ok := v4l2VideoNode(trim); ok {
			if meta {
				continue
			}
			devName := name
			if devName == "" {
				devName = node
			}
			out = append(out, Device{Kind: "v4l2", Name: devName, AltName: node, Type: "video"})
			continue
		}
		if strings.HasPrefix(trim, "/dev/") {
			continue
		}
		name = friendlyV4L2(trim)
	}
	if len(out) == 0 {
		return nil, &protocol.Error{
			Code:    protocol.EFFMPEGIncompatible,
			Message: "device listing did not contain any devices",
		}
	}
	return out, nil
}

// v4l2VideoNode reports a /dev/videoN path. meta is set when the rest of the
// line is a metadata marker, so the node stays out of the device list.
func v4l2VideoNode(trim string) (node string, meta bool, ok bool) {
	const prefix = "/dev/video"
	if !strings.HasPrefix(trim, prefix) {
		return "", false, false
	}
	rest := trim[len(prefix):]
	i := 0
	for i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
		i++
	}
	if i == 0 {
		return "", false, false
	}
	node = prefix + rest[:i]
	suffix := strings.TrimSpace(rest[i:])
	switch strings.ToLower(suffix) {
	case "":
		return node, false, true
	case "(metadata)", "metadata":
		return node, true, true
	default:
		return "", false, false
	}
}

func friendlyV4L2(line string) string {
	line = strings.TrimSuffix(strings.TrimSpace(line), ":")
	if i := strings.LastIndex(line, " ("); i > 0 && strings.HasSuffix(line, ")") {
		return strings.TrimSpace(line[:i])
	}
	return line
}
