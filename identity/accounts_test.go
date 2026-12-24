package identity_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/identity"
	"app/tests"
)

func TestActivePhoneNumberIsUnique(t *testing.T) {
	client := tests.New(t)
	createAccount(t, client, FIRST_PHONE)

	phoneNumber := FIRST_PHONE
	err := db.Transaction(client.Context(), func(txContext context.Context) error {
		return model.Create(txContext, &identity.StoredAccount{PhoneNumber: &phoneNumber})
	})
	if !db.IsUniqueViolation(err) {
		t.Errorf("got %v, want a unique violation", err)
	}
}

func TestPhoneNumberOfDeletedAccountCanBeUsedAgain(t *testing.T) {
	client := tests.New(t)
	deletedAccount := createAccount(t, client, FIRST_PHONE)
	executeSql(t, client, "update identity.accounts set deleted_at = now()")

	newAccount := createAccount(t, client, FIRST_PHONE)

	if newAccount.ID == deletedAccount.ID {
		t.Error("the new account has the id of the deleted one")
	}
	client.AssertDatabaseCount("identity.accounts", 2)
}
