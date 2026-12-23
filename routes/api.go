package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// API registers routes that belong to no business module, mounted under /v1.
// Contract routes live in their module's routes.go (docs/modules.md).
func API(route *routing.Router, cfg *config.Config) {}
