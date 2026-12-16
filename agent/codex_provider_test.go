package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

func fakeCodex(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"method":"initialize"'*) printf '%s\n' '{"id":1,"result":{}}' ;;
    *'"method":"thread/start"'*) printf '%s\n' '{"id":2,"result":{"thread":{"id":"thread-1"}}}' ;;
    *'"method":"turn/start"'*)
      printf '%s\n' '{"id":3,"result":{}}'
      printf '%s\n' '{"method":"item/completed","params":{"item":{"type":"agentMessage","text":"{\"text\":\"ready\",\"tool_calls\":[]}"}}}'
      printf '%s\n' '{"method":"turn/completed","params":{"turn":{"status":"completed"}}}'
      ;;
  esac
done
`
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestCodexProfileUsesLocalAppServer(t *testing.T) {
	fakeCodex(t)
	cfg := ConfigFrom("codex", "gpt-6-sol", "", "", "")
	if cfg.Provider() != "codex" || cfg.NeedsAPIKey() {
		t.Fatalf("config=%+v", cfg)
	}
	p, err := cfg.NewProvider()
	if err != nil {
		t.Fatal(err)
	}
	msg, stop, _, err := p.Complete(context.Background(), llm.CompletionRequest{Messages: []llm.Message{llm.UserText("hello")}})
	if err != nil {
		t.Fatal(err)
	}
	if stop != "end_turn" || !strings.Contains(msg.Text(), "ready") {
		t.Fatalf("message=%+v stop=%s", msg, stop)
	}
}

func TestCodexProfileNeverInheritsOpenAIKey(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "cloud-secret")
	cfg := ConfigFrom("codex", "", "", "profile-secret", "")
	if cfg.APIKey != "" {
		t.Fatal("Codex retained an API key")
	}
}

func TestCodexProfileRejectsProxy(t *testing.T) {
	fakeCodex(t)
	_, err := ConfigFrom("codex", "", "", "", "http://proxy.example:8080").NewProvider()
	if err == nil {
		t.Fatal("Codex accepted a proxy")
	}
}
