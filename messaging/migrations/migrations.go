// Package migrations holds the migrations of the messaging module. They create and
// change objects in the "messaging" PostgreSQL schema only (ADR 0002).
package migrations

import "go.laravel.com/db"

var All = []db.Migration{}
