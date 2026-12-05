// SPDX-License-Identifier: MIT

package protocol_test

import (
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

func TestExitCodeMapping(t *testing.T) {
	cases := []struct {
		code protocol.Code
		exit int
	}{
		{protocol.EUsage, 2},
		{protocol.EInputInvalid, 2},
		{protocol.EOptionNotAllowed, 2},
		{protocol.EPathInvalid, 2},
		{protocol.EExists, 2},
		{protocol.EFFMPEGNotFound, 3},
		{protocol.EFFMPEGIncompatible, 3},
		{protocol.EDeviceNotFound, 4},
		{protocol.EDeviceBusy, 4},
		{protocol.EDeviceLost, 4},
		{protocol.EFFMPEGFailed, 5},
		{protocol.ESeekOutOfRange, 5},
		{protocol.EEncoderUnavailable, 5},
		{protocol.ERemuxFailed, 5},
		{protocol.EStillFailed, 5},
		{protocol.EPartial, 6},
		{protocol.ETimeout, 7},
		{protocol.EBusy, 8},
		{protocol.EDiskLow, 9},
		{protocol.EDiskFull, 9},
		{protocol.EInternal, 70},
	}
	for _, tc := range cases {
		if got := protocol.ExitCode(tc.code); got != tc.exit {
			t.Errorf("%s: got %d want %d", tc.code, got, tc.exit)
		}
	}
	if got := protocol.ExitCode(protocol.Code("E_UNKNOWN")); got != 70 {
		t.Errorf("unknown code exit = %d", got)
	}
}
