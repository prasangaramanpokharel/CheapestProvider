-- +goose Up
-- Seed 5 credit packages with escalating bonuses. The rising bonus% anchors
-- users toward higher tiers (each step up is visibly better value) while the
-- platform margin still yields profit on the credits granted.
INSERT INTO credit_packages (name, price_usd, bonus_percent, sort_order, status) VALUES
	('Starter', 10,   0,  1, 'active'),   -- entry point, no bonus
	('Plus',    50,   8,  2, 'active'),   -- +$4 credits
	('Pro',     100,  15, 3, 'active'),   -- +$15 credits, "most popular" sweet spot
	('Business',500,  25, 4, 'active'),   -- +$125 credits
	('Scale',   1000, 40, 5, 'active')    -- +$400 credits, top anchor
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM credit_packages WHERE name IN ('Starter', 'Plus', 'Pro', 'Business', 'Scale');

