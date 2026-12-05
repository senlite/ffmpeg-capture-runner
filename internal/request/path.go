// SPDX-License-Identifier: MIT

package request

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// OutputKind selects the allowlisted suffix for an output path.
type OutputKind string

const (
	OutputVideo OutputKind = "video"
	OutputStill OutputKind = "still"
)

// OutputOptions controls where an output may be written.
type OutputOptions struct {
	Root      string
	Overwrite bool
	Kind      OutputKind
}

// OutputShapeError reports a path that fails the syntax allowlist.
// It does not look at the filesystem.
func OutputShapeError(path string, kind OutputKind) error {
	if path == "" || strings.ContainsAny(path, "\n\r\x00") {
		return pathInvalid("output path is empty or contains a control character")
	}
	lower := strings.ToLower(path)
	if strings.Contains(lower, "://") {
		return pathInvalid("output path uses a protocol prefix")
	}
	for _, prefix := range []string{"pipe:", "http:", "https:", "tcp:", "udp:", "concat:", "subfile:", "rtmp:", "rtsp:", "data:", "file:"} {
		if strings.HasPrefix(lower, prefix) {
			return pathInvalid("output path uses a protocol prefix")
		}
	}
	base := filepath.Base(path)
	if base == "." || base == string(filepath.Separator) || strings.HasPrefix(base, "-") {
		return pathInvalid("output name is not allowed")
	}
	ext := strings.ToLower(filepath.Ext(base))
	switch kind {
	case OutputVideo:
		if ext != ".mp4" && ext != ".mkv" {
			return pathInvalid("output extension is not mp4 or mkv")
		}
	case OutputStill:
		if ext != ".png" && ext != ".jpg" {
			return pathInvalid("output extension is not png or jpg")
		}
	default:
		return pathInvalid("output kind is not allowlisted")
	}
	return nil
}

// ValidateOutput checks syntax, the directory, and whether the file may be replaced.
func ValidateOutput(path string, opt OutputOptions) error {
	if err := OutputShapeError(path, opt.Kind); err != nil {
		return err
	}
	full := path
	if opt.Root != "" {
		if !filepath.IsAbs(path) {
			full = filepath.Join(opt.Root, path)
		}
		rel, err := filepath.Rel(filepath.Clean(opt.Root), filepath.Clean(full))
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return pathInvalid("output path escapes the root")
		}
	} else if !filepath.IsAbs(full) {
		return pathInvalid("output path must be absolute or under the root")
	}
	parent := filepath.Dir(full)
	info, err := os.Stat(parent)
	if err != nil || !info.IsDir() {
		return pathInvalid("output directory does not exist")
	}
	if _, err := os.Stat(full); err == nil && !opt.Overwrite {
		return &protocol.Error{Code: protocol.EExists, Message: "output already exists"}
	} else if err != nil && !os.IsNotExist(err) {
		return pathInvalid("output path cannot be used")
	}
	return nil
}

func pathInvalid(message string) error {
	return &protocol.Error{Code: protocol.EPathInvalid, Message: message}
}
