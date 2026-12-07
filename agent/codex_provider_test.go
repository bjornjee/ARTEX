package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

func TestCodexProfileUsesNativeProvider(t *testing.T) {
	t.Setenv("ARTEX_CODEX_GATEWAY_TOKEN", "local-secret")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/codex/completions" || r.Header.Get("Authorization") != "Bearer local-secret" {
			t.Errorf("request path=%s auth=%s", r.URL.Path, r.Header.Get("Authorization"))
		}
		var req struct {
			Model      string
			Completion llm.CompletionRequest
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		if req.Model != "gpt-6.1-terra" || len(req.Completion.Tools) != 1 || req.Completion.Tools[0].Name != "scan" {
			t.Errorf("request=%+v", req)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"message": llm.Message{Role: llm.RoleAssistant, Content: []llm.ContentBlock{{Type: llm.BlockToolUse, ID: "call-1", Name: "scan", Input: json.RawMessage(`{"target":"local"}`)}}}, "stop_reason": "tool_use", "usage": llm.Usage{}})
	}))
	defer server.Close()
	cfg := ConfigFrom("codex", "gpt-6.1-terra", server.URL, "", "")
	if cfg.Provider() != "codex" || cfg.NeedsAPIKey() {
		t.Fatalf("config=%+v", cfg)
	}
	p, err := cfg.NewProvider()
	if err != nil {
		t.Fatal(err)
	}
	msg, _, _, err := p.Complete(context.Background(), llm.CompletionRequest{Messages: []llm.Message{llm.UserText("scan")}, Tools: []llm.ToolSchema{{Name: "scan"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(msg.ToolUses()) != 1 || msg.ToolUses()[0].Name != "scan" {
		t.Fatalf("message=%+v", msg)
	}
}

func TestCodexProfileRequiresLocalGatewayToken(t *testing.T) {
	t.Setenv("ARTEX_CODEX_GATEWAY_TOKEN", "")
	if _, err := ConfigFrom("codex", "", "", "", "").NewProvider(); err == nil {
		t.Fatal("expected missing token error")
	}
}

func TestCodexProfileNeverInheritsOpenAIKey(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "cloud-secret")
	cfg := ConfigFrom("codex", "", "", "profile-secret", "")
	if cfg.APIKey != "" {
		t.Fatal("Codex retained an API key")
	}
}

func TestCodexProfileRejectsRemoteGateway(t *testing.T) {
	t.Setenv("ARTEX_CODEX_GATEWAY_TOKEN", "local-secret")
	_, err := ConfigFrom("codex", "", "http://example.com:18890", "", "").NewProvider()
	if err == nil {
		t.Fatal("Codex accepted a remote gateway")
	}
}

func TestCodexProfileRejectsProxy(t *testing.T) {
	t.Setenv("ARTEX_CODEX_GATEWAY_TOKEN", "local-secret")
	_, err := ConfigFrom("codex", "", "", "", "http://proxy.example:8080").NewProvider()
	if err == nil {
		t.Fatal("Codex gateway token could be sent through a proxy")
	}
}
