package migrations

import "go.laravel.com/db"

// All lists framework tables only; each business module adds its own migrations (ADR 0002).
var All = []db.Migration{
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
}
