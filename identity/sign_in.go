package identity

import (
	"context"
	"log/slog"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// signInResult is the contract's SignInResult schema.
type signInResult struct {
	SessionTokens
	IsNewAccount bool `json:"is_new_account"`
}

// signIn exchanges a correct code for a session. The code, the account, its
// role and the session are saved together or not at all.
func signIn(ctx context.Context, phoneNumber string, requestedApp clientApp, otpCode string) (signInResult, error) {
	var signedInResult signInResult
	var signInRefusal error
	err := db.Transaction(ctx, func(txContext context.Context) error {
		if err := lockPhoneNumber(txContext, phoneNumber); err != nil {
			return err
		}
		codeRefusal, err := verifyOtpCode(txContext, phoneNumber, requestedApp, otpCode)
		if err != nil || codeRefusal != nil {
			signInRefusal = codeRefusal

			return err
		}

		phoneAccount, isNewAccount, err := findOrCreateAccount(txContext, phoneNumber)
		if err != nil {
			return err
		}
		if phoneAccount.AccountStatus == DISABLED_STATUS {
			signInRefusal = errAccountDisabled

			return nil
		}
		if err := addAccountRole(txContext, phoneAccount.ID, AccountRole(requestedApp)); err != nil {
			return err
		}
		signedInResult.IsNewAccount = isNewAccount
		signedInResult.SessionTokens, err = startSession(txContext, phoneAccount.ID, requestedApp)

		return err
	})
	if err != nil {
		return signInResult{}, err
	}
	if signInRefusal != nil {
		return signInResult{}, signInRefusal
	}

	if _, isTestNumber := laravel.ServicesOf[*signInSettings](ctx).testCodeMap[phoneNumber]; isTestNumber {
		slog.WarnContext(ctx, "signed in with a test number", "phone_number", phoneNumber)
	}

	return signedInResult, nil
}

// findOrCreateAccount locks the account's row, so that it cannot be deleted or
// disabled between this check and the new session.
func findOrCreateAccount(txContext context.Context, phoneNumber string) (phoneAccount storedAccount, isNewAccount bool, err error) {
	phoneAccount, err = model.Query[storedAccount]().
		WhereEq("phone_number", phoneNumber).
		WhereNull("deleted_at").
		LockForUpdate().
		First(txContext)
	if !db.IsNotFound(err) {
		return phoneAccount, false, err
	}

	phoneAccount = storedAccount{PhoneNumber: &phoneNumber}
	err = model.Create(txContext, &phoneAccount)

	return phoneAccount, true, err
}

func addAccountRole(ctx context.Context, accountId uuid.UUID, accountRole AccountRole) error {
	_, err := db.Exec(ctx, `
		insert into identity.account_roles (account_id, role_name, created_at) values (?, ?, ?)
		on conflict do nothing`, accountId, accountRole, date.Now(ctx))

	return err
}
