// SPDX-License-Identifier: MIT

package protocol

// Error is a structured failure returned to callers.
type Error struct {
	Code    Code
	Message string
	Detail  map[string]any
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}
