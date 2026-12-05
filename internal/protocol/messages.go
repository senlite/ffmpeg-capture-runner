// SPDX-License-Identifier: MIT

package protocol

// Request is one JSON-lines operation.
type Request struct {
	ID   string         `json:"id"`
	Op   string         `json:"op"`
	Args map[string]any `json:"args"`
}

// Response is a success or failure reply.
type Response struct {
	ID     string         `json:"id"`
	OK     bool           `json:"ok"`
	Result map[string]any `json:"result,omitempty"`
	Error  *ErrorBody     `json:"error,omitempty"`
}

// ErrorBody is the structured error object inside a failure response.
type ErrorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Detail  map[string]any `json:"detail,omitempty"`
}

// Event is an asynchronous message for a live operation.
type Event struct {
	ID   string         `json:"id"`
	Name string         `json:"event"`
	Data map[string]any `json:"data"`
}
