package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "identity.sessions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("account_id").References("identity.accounts").CascadeOnDelete()
		table.Enum("client_app", "customer", "partner")
		table.Char("refresh_token_hash").Length(64).Unique()
		table.Timestamp("expires_at")
		table.Timestamp("revoked_at").Nullable()
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Index("account_id")
	})
}
