# ADR 001: Native local Codex provider

## Context
The local Codex login was reached through ARTEX's Ollama profile and OpenAI Chat Completions adapter.
That mislabeled the provider and required an unnecessary wire translation.

## Decision
Add a `codex` profile format and a local gateway protocol using ARTEX's provider neutral messages and tool schemas.
The gateway runs on host loopback and starts `codex app-server` under the signed-in host user.
ARTEX keeps tool execution, scope enforcement, persistence, and task orchestration.
The container receives only a local gateway token; no OpenAI API key is required.

## Consequences
Stored `codex` profiles require this version or newer; older binaries reject the profile format.
Codex completions currently arrive as one response, without live token streaming or usage counts.
Rollback: select a supported profile, convert or remove `codex` rows, then restore the prior binary and gateway together.

## Superseded
The HTTP gateway transport was replaced by direct app-server stdio in
[ADR 002](002-direct-codex-app-server.md).
