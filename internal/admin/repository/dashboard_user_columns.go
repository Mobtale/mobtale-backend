package repository

const dashboardUserColumns = `id, name, role, coalesce(brand_id, ''), coalesce(publisher_id, ''), token_prefix, created_at, disabled_at`
