// SPDX-License-Identifier: MIT

package devices

import "strings"

// ParseV4L2 reads a v4l2 device listing.
// A heading is the device name, and each /dev/video node under it is one entry.
func ParseV4L2(text string) ([]Device, error) {
	var out []Device
	name := ""
	for _, line := range strings.Split(text, "\n") {
		trim := strings.TrimSpace(strings.TrimRight(line, "\r"))
		if trim == "" {
			continue
		}
		if strings.HasPrefix(trim, "/dev/video") {
			devName := name
			if devName == "" {
				devName = trim
			}
			out = append(out, Device{Kind: "v4l2", Name: devName, AltName: trim, Type: "video"})
			continue
		}
		name = friendlyV4L2(trim)
	}
	return out, nil
}

func friendlyV4L2(line string) string {
	line = strings.TrimSuffix(strings.TrimSpace(line), ":")
	if i := strings.LastIndex(line, " ("); i > 0 && strings.HasSuffix(line, ")") {
		return strings.TrimSpace(line[:i])
	}
	return line
}
