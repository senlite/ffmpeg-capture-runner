// SPDX-License-Identifier: MIT

package protocol

// Code is a stable error identifier returned to callers.
type Code string

const (
	EUsage              Code = "E_USAGE"
	EInputInvalid       Code = "E_INPUT_INVALID"
	EOptionNotAllowed   Code = "E_OPTION_NOT_ALLOWED"
	EPathInvalid        Code = "E_PATH_INVALID"
	EExists             Code = "E_EXISTS"
	EFFMPEGNotFound     Code = "E_FFMPEG_NOT_FOUND"
	EFFMPEGIncompatible Code = "E_FFMPEG_INCOMPATIBLE"
	EDeviceNotFound     Code = "E_DEVICE_NOT_FOUND"
	EDeviceBusy         Code = "E_DEVICE_BUSY"
	EDeviceLost         Code = "E_DEVICE_LOST"
	EFFMPEGFailed       Code = "E_FFMPEG_FAILED"
	ESeekOutOfRange     Code = "E_SEEK_OUT_OF_RANGE"
	EEncoderUnavailable Code = "E_ENCODER_UNAVAILABLE"
	ERemuxFailed        Code = "E_REMUX_FAILED"
	EStillFailed        Code = "E_STILL_FAILED"
	EPartial            Code = "E_PARTIAL"
	ETimeout            Code = "E_TIMEOUT"
	EBusy               Code = "E_BUSY"
	EDiskLow            Code = "E_DISK_LOW"
	EDiskFull           Code = "E_DISK_FULL"
	EInternal           Code = "E_INTERNAL"
)

// ExitCode maps a stable error code to the process exit code.
// An unknown code is an internal fault and returns 70.
func ExitCode(code Code) int {
	switch code {
	case EUsage, EInputInvalid, EOptionNotAllowed, EPathInvalid, EExists:
		return 2
	case EFFMPEGNotFound, EFFMPEGIncompatible:
		return 3
	case EDeviceNotFound, EDeviceBusy, EDeviceLost:
		return 4
	case EFFMPEGFailed, ESeekOutOfRange, EEncoderUnavailable, ERemuxFailed, EStillFailed:
		return 5
	case EPartial:
		return 6
	case ETimeout:
		return 7
	case EBusy:
		return 8
	case EDiskLow, EDiskFull:
		return 9
	case EInternal:
		return 70
	default:
		return 70
	}
}
