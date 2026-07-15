-- 000009_seed_catalog (down)
DELETE FROM model_pricing WHERE model_id IN (
    SELECT id FROM models WHERE slug IN (
        'gpt-4o','gpt-4o-mini','claude-3-5-sonnet','claude-3-5-haiku',
        'gemini-1.5-pro','gemini-1.5-flash','deepseek-chat','deepseek-reasoner',
        'qwen-max','grok-2','moonshot-v1-8k'
    )
);
DELETE FROM models WHERE slug IN (
    'gpt-4o','gpt-4o-mini','claude-3-5-sonnet','claude-3-5-haiku',
    'gemini-1.5-pro','gemini-1.5-flash','deepseek-chat','deepseek-reasoner',
    'qwen-max','grok-2','moonshot-v1-8k'
);
DELETE FROM providers WHERE slug IN
    ('openai','anthropic','gemini','deepseek','qwen','grok','kimi');
