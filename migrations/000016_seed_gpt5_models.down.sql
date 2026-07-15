-- 000016_seed_gpt5_models (down)
DELETE FROM model_pricing WHERE model_id IN (
    SELECT id FROM models WHERE slug IN (
        'gpt-5.6-sol','gpt-5.6-terra','gpt-5.6-luna','gpt-5.5','gpt-5.4','gpt-5.4-mini','gpt-5.2'
    )
);
DELETE FROM models WHERE slug IN (
    'gpt-5.6-sol','gpt-5.6-terra','gpt-5.6-luna','gpt-5.5','gpt-5.4','gpt-5.4-mini','gpt-5.2'
);
