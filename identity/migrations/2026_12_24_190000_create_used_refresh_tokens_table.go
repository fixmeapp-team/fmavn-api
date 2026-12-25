package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A used refresh token is kept as long as its session, to notice when someone
// sends it again.
func createUsedRefreshTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "identity.used_refresh_tokens", func(table *schema.Blueprint) {
		table.Char("token_hash").Length(64).Primary()
		table.ForeignUUID("session_id").References("identity.sessions").CascadeOnDelete()
		table.Timestamp("used_at")

		table.Index("session_id")
	})
}
