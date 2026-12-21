package repository

const dashboardUserColumns = `id, name, role, coalesce(brand_id, ''), coalesce(publisher_id, ''), coalesce(token_prefix, ''), created_at, disabled_at,
	coalesce(email, ''), team_role, (email IS NOT NULL AND password_hash IS NULL)`
