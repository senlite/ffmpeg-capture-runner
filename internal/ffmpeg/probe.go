// SPDX-License-Identifier: MIT

package ffmpeg

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// MediaInfo is the video summary returned by probe.
type MediaInfo struct {
	DurationS  float64
	Width      int
	Height     int
	Codec      string
	FormatName string
}

// SiblingProbe is the ffprobe executable next to ffmpegPath.
func SiblingProbe(ffmpegPath string) string {
	name := "ffprobe"
	if runtime.GOOS == "windows" {
		name = "ffprobe.exe"
	}
	return filepath.Join(filepath.Dir(ffmpegPath), name)
}

// Probe reads duration, size and codec from a media file.
func Probe(ctx context.Context, ffprobe, path string) (MediaInfo, error) {
	if _, err := os.Stat(ffprobe); err != nil {
		return MediaInfo{}, &protocol.Error{Code: protocol.EFFMPEGNotFound, Message: "ffprobe was not found"}
	}
	cmd := exec.CommandContext(ctx, ffprobe,
		"-hide_banner", "-loglevel", "error",
		"-show_format", "-show_streams", "-of", "json",
		"file:"+filepath.ToSlash(path),
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return MediaInfo{}, &protocol.Error{Code: protocol.EFFMPEGFailed, Message: "probe failed"}
	}
	var doc struct {
		Format struct {
			Duration   string `json:"duration"`
			FormatName string `json:"format_name"`
		} `json:"format"`
		Streams []struct {
			CodecType string `json:"codec_type"`
			CodecName string `json:"codec_name"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &doc); err != nil {
		return MediaInfo{}, &protocol.Error{Code: protocol.EFFMPEGFailed, Message: "probe output is not json"}
	}
	info := MediaInfo{FormatName: doc.Format.FormatName}
	for _, stream := range doc.Streams {
		if stream.CodecType != "video" {
			continue
		}
		info.Codec = stream.CodecName
		info.Width = stream.Width
		info.Height = stream.Height
		break
	}
	if info.Codec == "" || info.Width <= 0 || info.Height <= 0 {
		return MediaInfo{}, &protocol.Error{Code: protocol.EFFMPEGFailed, Message: "probe found no video stream"}
	}
	duration, err := strconv.ParseFloat(doc.Format.Duration, 64)
	if err != nil || duration <= 0 {
		return MediaInfo{}, &protocol.Error{Code: protocol.EFFMPEGFailed, Message: "probe found no duration"}
	}
	info.DurationS = duration
	return info, nil
}
