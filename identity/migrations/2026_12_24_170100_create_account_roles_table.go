package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccountRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "identity.account_roles", func(table *schema.Blueprint) {
		table.ForeignUUID("account_id").References("identity.accounts").CascadeOnDelete()
		table.Enum("role_name", "customer", "partner")
		table.Timestamp("created_at")

		table.Primary("account_id", "role_name")
	})
}
