// Package codexwire defines ARTEX's local Codex gateway protocol.
package codexwire

import "github.com/Autumn-27/norma/llm"

type Request struct {
	Model      string                `json:"model"`
	Completion llm.CompletionRequest `json:"completion"`
}

type Response struct {
	Message    llm.Message `json:"message"`
	StopReason string      `json:"stop_reason"`
	Usage      llm.Usage   `json:"usage"`
}
