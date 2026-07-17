-- 000022_auto_pool (down)
-- Remove the seeded pool pricing/models/providers, then drop is_open. Pricing
-- and models cascade from provider removal, but we delete explicitly so a
-- partial up (is_open added, seeds applied) reverts cleanly either way.
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.slug IN ('glm-4-flash', 'minimax-text-01', 'llama-3.3-70b');

DELETE FROM models m USING providers p
 WHERE m.provider_id = p.id
   AND p.slug IN ('glm', 'minimax', 'llama');

DELETE FROM providers WHERE slug IN ('glm', 'minimax', 'llama');

ALTER TABLE providers DROP COLUMN IF EXISTS is_open;
