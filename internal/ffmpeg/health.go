// SPDX-License-Identifier: MIT

package ffmpeg

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

// ToolVersion is the wrapper version until a release tag is cut.
const ToolVersion = "0.1.0"

const probeTimeout = time.Second

// ToolInfo identifies this wrapper.
type ToolInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	License string `json:"license"`
}

// ProtocolInfo is the message protocol this binary speaks.
type ProtocolInfo struct {
	Current   string   `json:"current"`
	Supported []string `json:"supported"`
}

// VersionInfo is the body of `version --json`. It does not describe ffmpeg.
type VersionInfo struct {
	OK       bool         `json:"ok"`
	Tool     ToolInfo     `json:"tool"`
	Protocol ProtocolInfo `json:"protocol"`
}

// FFmpegInfo describes the resolved executable.
type FFmpegInfo struct {
	Path         string   `json:"path"`
	Version      string   `json:"version"`
	SHA256       string   `json:"sha256"`
	License      string   `json:"license"`
	Build        string   `json:"build"`
	Encoders     []string `json:"encoders"`
	InputFormats []string `json:"input_formats"`
}

// CapabilityFlags are the operations this build will attempt.
type CapabilityFlags struct {
	Record            bool `json:"record"`
	Still             bool `json:"still"`
	StillDuringRecord bool `json:"still_during_record"`
	Devices           bool `json:"devices"`
	Recover           bool `json:"recover"`
	HTTP              bool `json:"http"`
}

// Report is the body of `health --json`.
type Report struct {
	OK           bool            `json:"ok"`
	Tool         ToolInfo        `json:"tool"`
	Protocol     ProtocolInfo    `json:"protocol"`
	Status       string          `json:"status"`
	Reasons      []string        `json:"reasons"`
	FFmpeg       FFmpegInfo      `json:"ffmpeg"`
	Capabilities CapabilityFlags `json:"capabilities"`
}

// Version returns the wrapper identity. It never looks for ffmpeg.
func Version() VersionInfo {
	return VersionInfo{
		OK:       true,
		Tool:     toolInfo(),
		Protocol: protocolInfo(),
	}
}

// Health resolves ffmpeg, probes it and compares SHA256SUMS beside the binary.
// The returned exit code is 3 when the status is unavailable.
func Health(flag, envValue, binaryDir string, environ []string) (Report, int) {
	report := Report{
		OK:       true,
		Tool:     toolInfo(),
		Protocol: protocolInfo(),
		Status:   "unavailable",
		Reasons:  []string{},
		FFmpeg: FFmpegInfo{
			Encoders:     []string{},
			InputFormats: []string{},
		},
	}
	bin, err := Locate(LocateOptions{Flag: flag, Env: envValue, BinaryDir: binaryDir})
	if err != nil {
		report.Reasons = []string{"ffmpeg_not_found"}
		return report, protocol.ExitCode(protocol.EFFMPEGNotFound)
	}
	report.FFmpeg.Path = bin

	var versionText, encodersText, formatsText, sum string
	var versionErr, encodersErr error
	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		versionText, versionErr = probe(bin, environ, "-hide_banner", "-version")
	}()
	go func() {
		defer wg.Done()
		encodersText, encodersErr = probe(bin, environ, "-hide_banner", "-encoders")
	}()
	go func() {
		defer wg.Done()
		formatsText, _ = probe(bin, environ, "-hide_banner", "-formats")
	}()
	go func() {
		defer wg.Done()
		sum, _ = fileSHA256(bin)
	}()
	wg.Wait()

	if versionErr != nil || encodersErr != nil || !strings.Contains(versionText, "ffmpeg version") {
		report.Reasons = []string{"ffmpeg_not_found"}
		return report, protocol.ExitCode(protocol.EFFMPEGNotFound)
	}

	caps := ParseCapabilities(versionText, encodersText, formatsText)
	report.FFmpeg.Version = caps.Version
	report.FFmpeg.SHA256 = sum
	report.FFmpeg.License = caps.License
	report.FFmpeg.Build = caps.Build
	if caps.Encoders != nil {
		report.FFmpeg.Encoders = caps.Encoders
	}
	if caps.InputFormats != nil {
		report.FFmpeg.InputFormats = caps.InputFormats
	}

	if !caps.GPL {
		report.Reasons = []string{"ffmpeg_not_found"}
		return report, protocol.ExitCode(protocol.EFFMPEGIncompatible)
	}

	var reasons []string
	if !caps.HasLibx264 {
		reasons = append(reasons, "no_x264")
	}
	if expected, ok := expectedHash(bin); ok && !strings.EqualFold(expected, sum) {
		reasons = append(reasons, "ffmpeg_checksum_mismatch")
	}
	report.Capabilities = CapabilityFlags{
		Record:            true,
		Still:             true,
		StillDuringRecord: true,
		Devices:           true,
		Recover:           true,
		HTTP:              false,
	}
	if len(reasons) > 0 {
		report.Status = "degraded"
		report.Reasons = reasons
		return report, 0
	}
	report.Status = "available"
	return report, 0
}

func toolInfo() ToolInfo {
	return ToolInfo{Name: "ffmpeg-capture-runner", Version: ToolVersion, License: "MIT"}
}

func protocolInfo() ProtocolInfo {
	return ProtocolInfo{Current: "1", Supported: []string{"1"}}
}

func probe(bin string, environ []string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	if environ != nil {
		cmd.Env = environ
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	err := cmd.Run()
	return buf.String(), err
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func expectedHash(bin string) (string, bool) {
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(bin), "SHA256SUMS"))
	if err != nil {
		return "", false
	}
	base := filepath.Base(bin)
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if name == base {
			return strings.ToLower(fields[0]), true
		}
	}
	return "", false
}
