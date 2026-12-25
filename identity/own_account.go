package identity

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/apiproblems"
	"app/support/textrules"
	"app/system"
)

// vietnamZone decides which day it is for a birth date. Vietnam has no summer
// time, so no time zone database is needed.
var vietnamZone = time.FixedZone("Asia/Ho_Chi_Minh", 7*60*60)

var errEmptyChange = apiproblems.NewCodedProblem(http.StatusUnprocessableEntity, "validation_failed", "Send at least one field to change")

// accountBody is the contract's Account schema.
type accountBody struct {
	ID          uuid.UUID     `json:"id"`
	PhoneNumber *string       `json:"phone_number"`
	Roles       []AccountRole `json:"roles"`
	DisplayName *string       `json:"display_name"`
	Email       *string       `json:"email"`
	Language    string        `json:"language"`
	// AvatarUrl stays null until file uploads have a contract.
	AvatarUrl *string    `json:"avatar_url"`
	Gender    *string    `json:"gender"`
	BirthOn   *date.Date `json:"birth_on"`
	CreatedAt time.Time  `json:"created_at"`
}

// accountUpdateBody is the contract's AccountUpdate schema. A field that is
// missing is not Present; one that is null has a nil Value.
type accountUpdateBody struct {
	DisplayName validation.Sometimes[*string]    `json:"display_name"`
	Email       validation.Sometimes[*string]    `json:"email"`
	Language    validation.Sometimes[string]     `json:"language"`
	Gender      validation.Sometimes[*string]    `json:"gender"`
	BirthOn     validation.Sometimes[*date.Date] `json:"birth_on"`
}

func (updateBody *accountUpdateBody) Rules() validation.Rules {
	return validation.For(updateBody,
		rule.Field(&updateBody.DisplayName, textrules.ReadableText{}, rule.Max(100)),
		rule.Field(&updateBody.Email, textrules.ReadableText{}, rule.Email, rule.Max(254)),
		rule.Field(&updateBody.Language, rule.Required, rule.In(system.ListSupportedLanguages()...)),
		rule.Field(&updateBody.Gender, textrules.ReadableText{}, rule.In("female", "male", "other")),
		rule.Field(&updateBody.BirthOn, rule.Func(refuseFutureBirth)),
	)
}

func refuseFutureBirth(ctx context.Context, checkedField validation.Field) error {
	birthDate, isDate := checkedField.Value.(date.Date)
	if isDate && !birthDate.Before(date.TodayIn(ctx, vietnamZone)) {
		return checkedField.Fail("The :attribute must be in the past.")
	}

	return nil
}

func showOwnAccount(webRequest *web.Request) *web.Response {
	currentAccount := GetCurrentAccount(webRequest)
	ownAccount, err := model.Find[storedAccount](webRequest, currentAccount.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(accountBody{
		ID:          ownAccount.ID,
		PhoneNumber: ownAccount.PhoneNumber,
		Roles:       currentAccount.AccountRoles,
		DisplayName: ownAccount.DisplayName,
		Email:       ownAccount.Email,
		Language:    ownAccount.Language,
		Gender:      ownAccount.Gender,
		BirthOn:     ownAccount.BirthOn,
		CreatedAt:   ownAccount.CreatedAt.UTC(),
	})
}

func updateOwnAccount(webRequest *web.Request) *web.Response {
	updateBody, err := webRequest.Validate[accountUpdateBody]()
	if err != nil {
		return web.Fail(err)
	}
	changedValues := listChangedValues(updateBody)
	if len(changedValues) == 0 {
		return web.Fail(errEmptyChange)
	}

	ownAccount, err := model.Find[storedAccount](webRequest, GetCurrentAccount(webRequest).ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(webRequest, &ownAccount, changedValues); err != nil {
		return web.Fail(err)
	}

	return showOwnAccount(webRequest)
}

func deleteOwnAccount(webRequest *web.Request) *web.Response {
	if err := deleteAccount(webRequest, GetCurrentAccount(webRequest).ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// listChangedValues has only the fields that were sent.
func listChangedValues(updateBody accountUpdateBody) db.Values {
	changedValues := db.Values{}
	if updateBody.DisplayName.Present {
		changedValues["display_name"] = updateBody.DisplayName.Value
	}
	if updateBody.Email.Present {
		changedValues["email"] = updateBody.Email.Value
	}
	if updateBody.Language.Present {
		changedValues["language"] = updateBody.Language.Value
	}
	if updateBody.Gender.Present {
		changedValues["gender"] = updateBody.Gender.Value
	}
	if updateBody.BirthOn.Present {
		changedValues["birth_on"] = updateBody.BirthOn.Value
	}

	return changedValues
}
