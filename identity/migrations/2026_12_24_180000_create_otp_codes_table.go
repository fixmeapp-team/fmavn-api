package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Every requested code keeps its row for a while: the rows of the last hour are
// what the limit per phone number counts.
func createOtpCodesTable(ctx context.Context) error {
	return schema.Create(ctx, "identity.otp_codes", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("phone_number").Length(20)
		table.Enum("client_app", "customer", "partner")
		table.Char("code_hash").Length(64)
		table.Integer("wrong_attempt_count").Default(0)
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Index("phone_number", "created_at")
		table.Index("created_at")
	})
}
