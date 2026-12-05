// SPDX-License-Identifier: MIT

package devices

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// ParseV4L2 reads a canned v4l2 device listing.
//
// A name line sets the friendly name. A /dev/videoN line adds that node.
// A /dev/videoN line marked "(metadata)" is skipped. Any other /dev line,
// including /dev/media*, is ignored and does not change the name used for
// the next node. A live listing is ListV4L2, which reads /dev and sysfs
// directly and does not use v4l2-ctl.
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

const (
	// DefaultDevRoot is the device directory a live Linux listing reads.
	DefaultDevRoot = "/dev"
	// DefaultSysRoot is the sysfs root a live Linux listing reads.
	// Each name is the file class/video4linux/videoN/name under this root.
	DefaultSysRoot = "/sys"
)

// ListV4L2 lists capture devices from devRoot (DefaultDevRoot on Linux) and
// reads each friendly name from sysRoot (DefaultSysRoot). It does not run
// v4l2-ctl and it does not parse a text listing.
//
// A node is a directory entry whose name is video followed by digits. It is
// kept when it is a character device, which is what /dev/videoN is on Linux,
// or a regular file, so a fixture tree can stand in for /dev. /dev/media* and
// any other name are ignored.
//
// Metadata-only nodes are skipped with one rule: when class/video4linux/videoN/index
// is an integer other than 0 and another enumerated videoN shares the same
// device identity, the node is left out. Identity is the target of the device
// symlink, or the trimmed text of a regular device file in a fixture tree.
// A missing index, an index of 0, or an index other than 0 with no sibling
// keeps the node. An empty directory is an empty list.
func ListV4L2(devRoot, sysRoot string) ([]Device, error) {
	entries, err := os.ReadDir(devRoot)
	if err != nil {
		return nil, err
	}
	nodes := make([]v4lNode, 0, len(entries))
	for _, entry := range entries {
		number, ok := videoNodeNumber(entry.Name())
		if !ok || !includeV4LNode(devRoot, entry) {
			continue
		}
		sysNode := filepath.Join(sysRoot, "class", "video4linux", entry.Name())
		friendly, _ := readTrimmed(filepath.Join(sysNode, "name"))
		if friendly == "" {
			friendly = "/dev/" + entry.Name()
		}
		nodes = append(nodes, v4lNode{
			number:   number,
			name:     entry.Name(),
			index:    v4lIndex(filepath.Join(sysNode, "index")),
			identity: deviceIdentity(filepath.Join(sysNode, "device")),
			friendly: friendly,
		})
	}
	counts := make(map[string]int, len(nodes))
	for _, node := range nodes {
		if node.identity != "" {
			counts[node.identity]++
		}
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].number < nodes[j].number })
	var out []Device
	for _, node := range nodes {
		if node.index != nil && *node.index != 0 && node.identity != "" && counts[node.identity] > 1 {
			continue
		}
		out = append(out, Device{
			Kind:    "v4l2",
			Name:    node.friendly,
			AltName: "/dev/" + node.name,
			Type:    "video",
		})
	}
	return out, nil
}

type v4lNode struct {
	number   int
	name     string
	index    *int
	identity string
	friendly string
}

func videoNodeNumber(name string) (int, bool) {
	const prefix = "video"
	if !strings.HasPrefix(name, prefix) {
		return 0, false
	}
	rest := name[len(prefix):]
	number, err := strconv.Atoi(rest)
	if err != nil || number < 0 || strconv.Itoa(number) != rest {
		return 0, false
	}
	return number, true
}

func includeV4LNode(devRoot string, entry os.DirEntry) bool {
	info, err := entry.Info()
	if err != nil {
		return false
	}
	if info.Mode()&os.ModeSymlink != 0 {
		info, err = os.Stat(filepath.Join(devRoot, entry.Name()))
		if err != nil {
			return false
		}
	}
	if info.IsDir() {
		return false
	}
	return info.Mode().IsRegular() || info.Mode()&os.ModeCharDevice != 0
}

func v4lIndex(path string) *int {
	text, ok := readTrimmed(path)
	if !ok || text == "" {
		return nil
	}
	number, err := strconv.Atoi(text)
	if err != nil {
		return nil
	}
	return &number
}

func deviceIdentity(path string) string {
	info, err := os.Lstat(path)
	if err != nil {
		return ""
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return ""
		}
		return target
	}
	text, ok := readTrimmed(path)
	if !ok {
		return ""
	}
	return text
}

func readTrimmed(path string) (string, bool) {
	body, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(body)), true
}
