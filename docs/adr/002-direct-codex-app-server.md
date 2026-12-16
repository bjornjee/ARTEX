# ADR 002: Direct Codex app-server in ARTEX

## Context
The separate HTTP gateway was stopped, leaving saved Codex profiles unusable.
ARTEX runs in Docker while the user's Codex login lives on the host.

## Decision
The Codex provider launches the pinned Codex CLI over stdio inside the ARTEX
service, with at most four subprocesses per profile. The local Compose overlay
mounts only the host auth file read-only; startup copies it to private tmpfs.
Codex built-in tools are disabled. ARTEX owns tool calls, scope gates, and reports.

## Consequences
The ARTEX service can read the Codex login; task workers cannot. No HTTP
listener or gateway token exists. Stored Codex profile URLs are ignored and
cleared on save. A missing CLI or login fails the model call closed.
Rollback: stop Codex tasks, select a non-Codex profile, and restore the previous
image and Compose overlay. The retired gateway is not started automatically.
