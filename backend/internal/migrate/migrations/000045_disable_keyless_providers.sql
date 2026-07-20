-- +goose Up
-- 000045_disable_keyless_providers (up)
-- These providers have no API key wired today, so every call to them fails. Keep
-- the rows (re-enabling is one admin toggle once a key is added) but disable them
-- so they stay out of routing/auto chains and the admin page stops advertising
-- dead backends. The live providers (openai, deepseek, kimi, glm, comet, llama
-- via GROQ_API_KEY) stay enabled.
UPDATE providers SET enabled = false
 WHERE slug IN ('anthropic', 'qwen', 'gemini', 'grok', 'minimax');

-- +goose Down
-- 000045_disable_keyless_providers (down)
UPDATE providers SET enabled = true
 WHERE slug IN ('anthropic', 'qwen', 'gemini', 'grok', 'minimax');
