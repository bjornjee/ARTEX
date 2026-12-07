package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/Autumn-27/artex/codexwire"
	"github.com/Autumn-27/norma/llm"
)

type codexProvider struct {
	client *http.Client
	url    string
	model  string
	token  string
}

func newCodexProvider(c Config, client *http.Client) (llm.Provider, error) {
	if c.Proxy != "" {
		return nil, errors.New("Codex gateway cannot use an HTTP proxy")
	}
	token := os.Getenv("ARTEX_CODEX_GATEWAY_TOKEN")
	if token == "" {
		return nil, errors.New("ARTEX_CODEX_GATEWAY_TOKEN is required for Codex")
	}
	u, err := url.Parse(strings.TrimRight(c.BaseURL, "/"))
	if err != nil || u.Scheme != "http" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" {
		return nil, errors.New("Codex gateway base URL must be an HTTP origin")
	}
	switch u.Hostname() {
	case "127.0.0.1", "localhost", "host.docker.internal":
	default:
		return nil, errors.New("Codex gateway must be on this host")
	}
	return &codexProvider{client: client, url: u.String() + "/v1/codex/completions", model: c.Model, token: token}, nil
}

func (p *codexProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error) {
	var empty llm.Message
	body, err := json.Marshal(codexwire.Request{Model: p.model, Completion: req})
	if err != nil {
		return empty, "", llm.Usage{}, err
	}
	if len(body) > 8<<20 {
		return empty, "", llm.Usage{}, errors.New("Codex request exceeds 8 MiB")
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(body))
	if err != nil {
		return empty, "", llm.Usage{}, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.token)
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return empty, "", llm.Usage{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20+1))
	if err != nil {
		return empty, "", llm.Usage{}, err
	}
	if len(data) > 8<<20 {
		return empty, "", llm.Usage{}, errors.New("Codex response exceeds 8 MiB")
	}
	if resp.StatusCode != http.StatusOK {
		return empty, "", llm.Usage{}, fmt.Errorf("Codex gateway returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	var result codexwire.Response
	if err := json.Unmarshal(data, &result); err != nil {
		return empty, "", llm.Usage{}, err
	}
	if result.Message.Role != llm.RoleAssistant {
		return empty, "", llm.Usage{}, errors.New("Codex gateway returned a non-assistant message")
	}
	return result.Message, result.StopReason, result.Usage, nil
}

func (p *codexProvider) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
	return func(yield func(llm.StreamEvent, error) bool) {
		msg, stop, usage, err := p.Complete(ctx, req)
		if err != nil {
			yield(llm.StreamEvent{}, err)
			return
		}
		if !yield(llm.StreamEvent{Type: llm.SEMessageStart}, nil) {
			return
		}
		for i, block := range msg.Content {
			switch block.Type {
			case llm.BlockText:
				if !yield(llm.StreamEvent{Type: llm.SETextDelta, Text: block.Text}, nil) {
					return
				}
			case llm.BlockToolUse:
				if !yield(llm.StreamEvent{Type: llm.SEToolUseStart, ToolID: block.ID, ToolName: block.Name, ToolIndex: i}, nil) {
					return
				}
				if !yield(llm.StreamEvent{Type: llm.SEToolInputJSON, Text: string(block.Input)}, nil) {
					return
				}
			}
		}
		if !yield(llm.StreamEvent{Type: llm.SEMessageDelta, StopReason: stop, Usage: usage}, nil) {
			return
		}
		yield(llm.StreamEvent{Type: llm.SEMessageStop}, nil)
	}
}
