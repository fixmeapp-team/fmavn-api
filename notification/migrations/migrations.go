// Package migrations holds the migrations of the notification module. They create and
// change objects in the "notification" PostgreSQL schema only (ADR 0002).
package migrations

import "go.laravel.com/db"

var All = []db.Migration{}
