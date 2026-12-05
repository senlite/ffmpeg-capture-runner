// SPDX-License-Identifier: MIT

// Package devices parses capture-device listings.
//
// On Windows the listing is ffmpeg's dshow device list. On Linux the listing
// is the /dev/video* directory plus each node's name file under
// /sys/class/video4linux. Linux enumeration does not shell out to v4l2-ctl.
package devices
