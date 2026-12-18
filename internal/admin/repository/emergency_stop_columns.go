package repository

const emergencyStopColumns = `id, reason, started_by, started_at, coalesce(cleared_by, ''), cleared_at`
