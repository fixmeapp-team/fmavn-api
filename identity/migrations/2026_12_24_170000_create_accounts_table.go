package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAccountsTable(ctx context.Context) error {
	if _, err := db.Exec(ctx, "create schema if not exists identity"); err != nil {
		return err
	}

	err := schema.Create(ctx, "identity.accounts", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("phone_number").Length(20).Nullable()
		table.String("display_name").Length(100).Nullable()
		table.String("email").Length(254).Nullable()
		table.String("language").Length(35).Default("vi")
		table.Enum("gender", "female", "male", "other").Nullable()
		table.Date("birth_on").Nullable()
		table.Enum("account_status", "active", "disabled").Default("active")
		table.Timestamp("created_at")
		table.Timestamp("updated_at")
		table.Timestamp("deleted_at").Nullable()

		table.Check("accounts_phone_number_check", "phone_number is not null or deleted_at is not null")
	})
	if err != nil {
		return err
	}

	// A deleted account keeps its row, and its phone number may sign up again.
	_, err = db.Exec(ctx, "create unique index accounts_phone_number_unique on identity.accounts (phone_number) where deleted_at is null")

	return err
}
