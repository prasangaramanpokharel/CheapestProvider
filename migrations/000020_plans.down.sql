-- 000020_plans (down)

DROP INDEX IF EXISTS uq_plan_enrollments_active;
DROP INDEX IF EXISTS idx_plan_enrollments_user;
DROP TABLE IF EXISTS plan_enrollments;
DROP TABLE IF EXISTS plans;
