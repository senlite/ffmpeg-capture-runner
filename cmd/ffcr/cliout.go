// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

func writeOK(id string, result map[string]any) int {
	if err := json.NewEncoder(os.Stdout).Encode(protocol.Response{ID: id, OK: true, Result: result}); err != nil {
		return protocol.ExitCode(protocol.EInternal)
	}
	return 0
}

func writeFailure(id string, err error) int {
	body := protocol.ErrorBody{Code: string(protocol.EInternal), Message: "internal error"}
	code := protocol.EInternal
	var pe *protocol.Error
	if errors.As(err, &pe) && pe != nil {
		code = pe.Code
		body.Code = string(pe.Code)
		body.Message = pe.Message
		if len(pe.Detail) > 0 {
			body.Detail = pe.Detail
		}
	} else if err != nil {
		body.Message = err.Error()
	}
	_ = json.NewEncoder(os.Stdout).Encode(protocol.Response{ID: id, OK: false, Error: &body})
	return protocol.ExitCode(code)
}

func executableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exe)
}

func osGetenvFFMPEG() string {
	return os.Getenv("FFCR_FFMPEG")
}
