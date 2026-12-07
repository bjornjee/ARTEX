package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/codexwire"
)

func TestGatewayRejectsMissingToken(t *testing.T) {
	h := newHandler("local-secret", func(context.Context, completionRequest) (completionResult, error) {
		t.Fatal("model should not run without local token")
		return completionResult{}, nil
	})
	r := httptest.NewRequest(http.MethodPost, "/v1/codex/completions", strings.NewReader(`{"model":"gpt-6.1-terra","completion":{"Messages":[{"role":"user","content":[{"type":"text","text":"hello"}]}]}}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestGatewayReturnsARTEXToolCall(t *testing.T) {
	h := newHandler("local-secret", func(_ context.Context, req completionRequest) (completionResult, error) {
		if req.Model != "gpt-6.1-terra" {
			t.Fatalf("model = %q", req.Model)
		}
		return completionResult{ToolCalls: []toolCall{{Name: "scan", InputJSON: `{"target":"localhost"}`}}}, nil
	})
	r := httptest.NewRequest(http.MethodPost, "/v1/codex/completions", strings.NewReader(`{"model":"gpt-6.1-terra","completion":{"Messages":[{"role":"user","content":[{"type":"text","text":"scan"}]}],"Tools":[{"name":"scan"}]}}`))
	r.Header.Set("Authorization", "Bearer local-secret")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var got codexwire.Response
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.StopReason != "tool_use" || len(got.Message.ToolUses()) != 1 || got.Message.ToolUses()[0].Name != "scan" || string(got.Message.ToolUses()[0].Input) != `{"target":"localhost"}` {
		t.Fatalf("unexpected completion: %+v", got)
	}
}

func TestGatewayRejectsUnlistedTool(t *testing.T) {
	h := newHandler("local-secret", func(context.Context, completionRequest) (completionResult, error) {
		return completionResult{ToolCalls: []toolCall{{Name: "other", InputJSON: `{}`}}}, nil
	})
	r := httptest.NewRequest(http.MethodPost, "/v1/codex/completions", strings.NewReader(`{"model":"gpt-6.1-terra","completion":{"Messages":[{"role":"user","content":[{"type":"text","text":"hello"}]}]}}`))
	r.Header.Set("Authorization", "Bearer local-secret")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", w.Code)
	}
}

func TestCodexChildEnvironmentExcludesGatewayToken(t *testing.T) {
	t.Setenv("ARTEX_CODEX_GATEWAY_TOKEN", "local-secret")
	t.Setenv("ARTEX_ADMIN_PASSWORD", "admin-secret")
	t.Setenv("OPENAI_API_KEY", "cloud-secret")
	joined := strings.Join(codexEnv(), "\n")
	for _, secret := range []string{"local-secret", "admin-secret", "cloud-secret"} {
		if strings.Contains(joined, secret) {
			t.Fatalf("Codex child environment contains a host secret")
		}
	}
}

func TestGatewayRequiresBearerScheme(t *testing.T) {
	h := newHandler("local-secret", func(context.Context, completionRequest) (completionResult, error) {
		t.Fatal("model should not run without Bearer authentication")
		return completionResult{}, nil
	})
	r := httptest.NewRequest(http.MethodPost, "/v1/codex/completions", strings.NewReader(`{"model":"m","completion":{"Messages":[{"role":"user","content":[{"type":"text","text":"hi"}]}]}}`))
	r.Header.Set("Authorization", "local-secret")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestGatewayRejectsOversizedBody(t *testing.T) {
	h := newHandler("local-secret", func(context.Context, completionRequest) (completionResult, error) {
		t.Fatal("model should not run for an oversized request")
		return completionResult{}, nil
	})
	body := `{"model":"m","completion":{"Messages":[{"role":"user","content":[{"type":"text","text":"hi"}]}]}}` + strings.Repeat(" ", maxRequestBytes)
	r := httptest.NewRequest(http.MethodPost, "/v1/codex/completions", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer local-secret")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", w.Code)
	}
}
