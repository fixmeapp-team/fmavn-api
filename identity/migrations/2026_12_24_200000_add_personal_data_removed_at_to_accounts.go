package migrations

import (
	"context"

	"go.laravel.com/db"
)

// The time tells a cleaned account from one that is still waiting.
func addPersonalDataRemovedAt(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table identity.accounts add column personal_data_removed_at timestamp null")

	return err
}
