// Package migrations holds the migrations of the identity module. They create and
// change objects in the "identity" PostgreSQL schema only (ADR 0002).
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_24_170000_create_accounts_table", Run: createAccountsTable},
	{Name: "2026_12_24_170100_create_account_roles_table", Run: createAccountRolesTable},
	{Name: "2026_12_24_170200_create_sessions_table", Run: createSessionsTable},
	{Name: "2026_12_24_180000_create_otp_codes_table", Run: createOtpCodesTable},
	{Name: "2026_12_24_190000_create_used_refresh_tokens_table", Run: createUsedRefreshTokensTable},
	{Name: "2026_12_24_200000_add_personal_data_removed_at_to_accounts", Run: addPersonalDataRemovedAt},
}
