-- 000024_comet_provider (down)
-- Remove the CometAPI provider, its models, and pricing.
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.slug IN ('gpt-5.6-sol', 'claude-sonnet-5');

DELETE FROM models m USING providers p
 WHERE m.provider_id = p.id
   AND p.slug = 'comet';

DELETE FROM providers WHERE slug = 'comet';
