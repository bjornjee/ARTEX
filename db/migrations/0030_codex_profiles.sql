-- Local Codex profiles use the host app-server login and need no stored API key.
-- The idempotent schema also installs this constraint on startup.
ALTER TABLE llm_profiles DROP CONSTRAINT IF EXISTS llm_profiles_format_check;
ALTER TABLE llm_profiles ADD CONSTRAINT llm_profiles_format_check
    CHECK (format IN ('openai','anthropic','openai-responses','ollama','codex','bedrock-gateway'));
