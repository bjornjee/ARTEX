package db

import (
	"fmt"
	"testing"
	"time"
)

func TestCodexProfileSwitchClearsAPIKey(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	t.Cleanup(func() { d.Close() })
	name := fmt.Sprintf("t-codex-clear-key-%d", time.Now().UnixNano())
	id, err := d.SaveProfile(&LLMProfile{Name: name, Format: "openai", Model: "m", APIKey: "synthetic-key"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { deleteTestProfile(t, d, id) })
	if _, err := d.SaveProfile(&LLMProfile{ID: id, Name: name, Format: "codex", Model: "m"}); err != nil {
		t.Fatal(err)
	}
	got, err := d.ProfileByID(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.APIKey != "" || got.APIKeyHint != "" {
		t.Fatal("Codex profile retained the previous API key or its hint")
	}
}
