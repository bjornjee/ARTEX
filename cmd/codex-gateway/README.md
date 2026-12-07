# Local Codex gateway

The gateway runs on the Mac and launches `codex app-server --stdio` for each
ARTEX completion. Codex uses the Mac's existing ChatGPT login. ARTEX keeps its
own planner, tools, scope rules, and sandbox runner. No OpenAI API key is used.

## Start

1. Run `codex login status` on the Mac and confirm it says `Logged in using ChatGPT`.
2. Put a random `ARTEX_CODEX_GATEWAY_TOKEN` in an ignored, mode-600 `.env.local`.
3. Start the host gateway from this checkout:

   ```sh
   ARTEX_CODEX_GATEWAY_TOKEN="$(sed -n 's/^ARTEX_CODEX_GATEWAY_TOKEN=//p' .env.local)" go run ./cmd/codex-gateway
   ```

4. Set `ARTEX_LLM_PRIVATE_ENDPOINTS=host.docker.internal:18890` in `.env.local`.
   Start the local Compose overlay with `OPENAI_API_KEY` unset. The overlay
   explicitly clears cloud API key variables inside ARTEX.
5. In ARTEX, create a **Codex** profile with base URL
   `http://host.docker.internal:18890` and a Codex model available to your
   signed-in account. Leave the profile API key blank, activate the profile,
   and pin it to the task if needed.

The gateway listens only on `127.0.0.1:18890`; the shared token authenticates
ARTEX's Docker-to-host request. This is a local bridge secret, not an OpenAI API
key. The gateway caps concurrent Codex processes at four and passes a small
environment allowlist to each child. Codex's built-in tools are disabled;
ARTEX's guarded tools execute target actions. Token usage is not currently
reported back to ARTEX's counters.

Codex model-side safety rules still apply to requests made through the gateway.
