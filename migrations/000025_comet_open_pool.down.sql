-- 000025_comet_open_pool (down)
-- Revert CometAPI to a closed provider, remove the added open models, restore
-- the original claude-sonnet-5 seed price, and re-add the placeholder model.
UPDATE model_pricing pr SET input_cost = 3.00, output_cost = 15.00
  FROM models m
 WHERE pr.model_id = m.id AND pr.effective_to IS NULL
   AND m.slug = 'claude-sonnet-5' AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet');

DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet')
   AND m.slug IN ('deepseek-v4-flash', 'deepseek-v3.2', 'gpt-4.1-nano-2025-04-14');

DELETE FROM models
 WHERE provider_id = (SELECT id FROM providers WHERE slug = 'comet')
   AND slug IN ('deepseek-v4-flash', 'deepseek-v3.2', 'gpt-4.1-nano-2025-04-14');

UPDATE providers SET is_open = false WHERE slug = 'comet';
