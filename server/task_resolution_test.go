package server

import (
	"testing"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

func TestCodexProfileResolutionNeedsNoAPIKey(t *testing.T) {
	cfg := agent.ConfigFrom("codex", "gpt-6-sol", "", "", "")
	s := &Server{provByProfile: map[int64]*provEntry{5: {cfg: cfg}}}
	p := &db.LLMProfile{ID: 5, Name: "Codex local", Format: "codex", Model: "gpt-6-sol"}
	got := s.resolutionFromProfile(p, "task_chain")
	if !got.Available {
		t.Fatalf("Codex profile unavailable: %s", got.Reason)
	}
}
