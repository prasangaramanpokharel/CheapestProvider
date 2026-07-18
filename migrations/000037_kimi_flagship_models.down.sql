-- 000037_kimi_flagship_models (down)
-- Drop the seeded Kimi flagship + coding models and their pricing.
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.slug IN ('kimi-k3', 'kimi-k2.6', 'kimi-k2.5', 'kimi-k2.7-code-highspeed');

DELETE FROM models
 WHERE slug IN ('kimi-k3', 'kimi-k2.6', 'kimi-k2.5', 'kimi-k2.7-code-highspeed');
