package identity

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// usedTokenState is a used refresh token with its session, when that is active.
type usedTokenState struct {
	SessionId uuid.UUID `db:"session_id"`
	ClientApp clientApp
	UsedAt    time.Time
}

// refreshSession exchanges a refresh token for new tokens. The session's row
// stays locked meanwhile, so the same token sent twice at once works only once.
func refreshSession(ctx context.Context, refreshToken string) (SessionTokens, error) {
	var newTokens SessionTokens
	var refreshRefusal error
	err := db.Transaction(ctx, func(txContext context.Context) error {
		currentTime := date.Now(txContext).UTC().Truncate(time.Second)
		givenHash := hashRefreshToken(refreshToken)

		foundSession, err := model.Query[storedSession]().WhereEq("refresh_token_hash", givenHash).LockForUpdate().First(txContext)
		if db.IsNotFound(err) {
			refreshRefusal, err = refuseUnknownToken(txContext, givenHash, currentTime)

			return err
		}
		if err != nil {
			return err
		}
		if !isSessionActive(foundSession, currentTime) {
			refreshRefusal = errSessionEnded

			return nil
		}

		sessionAccount, err := model.Query[storedAccount]().WhereEq("id", foundSession.AccountID).First(txContext)
		if err != nil {
			return err
		}
		if sessionAccount.DeletedAt != nil {
			refreshRefusal = errSessionEnded

			return nil
		}
		if sessionAccount.AccountStatus == DISABLED_STATUS {
			refreshRefusal = errAccountDisabled

			return nil
		}

		newTokens, err = replaceRefreshToken(txContext, foundSession, currentTime)

		return err
	})
	if err != nil {
		return SessionTokens{}, err
	}

	return newTokens, refreshRefusal
}

func replaceRefreshToken(txContext context.Context, activeSession storedSession, currentTime time.Time) (SessionTokens, error) {
	_, err := db.Exec(txContext, "insert into identity.used_refresh_tokens (token_hash, session_id, used_at) values (?, ?, ?)",
		activeSession.RefreshTokenHash, activeSession.ID, currentTime)
	if err != nil {
		return SessionTokens{}, err
	}

	refreshToken := generateRefreshToken()
	err = model.Update(txContext, &activeSession, db.Values{
		"refresh_token_hash": hashRefreshToken(refreshToken),
		"expires_at":         currentTime.Add(REFRESH_TOKEN_LIFETIME),
	})
	if err != nil {
		return SessionTokens{}, err
	}

	return makeSessionTokens(txContext, activeSession, refreshToken, currentTime)
}

// refuseUnknownToken ends the session when the token was used before: either
// it was stolen, or the app never got the answer to its last refresh. The two
// look the same, so the person signs in again.
func refuseUnknownToken(txContext context.Context, givenHash string, currentTime time.Time) (tokenRefusal error, err error) {
	usedToken, err := db.SelectOne[usedTokenState](txContext, `
		select sessions.id as session_id, sessions.client_app, used_refresh_tokens.used_at
		from identity.used_refresh_tokens
		join identity.sessions on sessions.id = used_refresh_tokens.session_id
		where used_refresh_tokens.token_hash = ? and sessions.revoked_at is null and sessions.expires_at > ?
		for update of sessions`, givenHash, currentTime)
	if db.IsNotFound(err) {
		return errSessionEnded, nil
	}
	if err != nil {
		return nil, err
	}

	if err := revokeSession(txContext, usedToken.SessionId); err != nil {
		return nil, err
	}
	// A short time since the first use hints at a lost answer, a long one at theft.
	slog.WarnContext(txContext, "refresh token used again, session ended",
		"session_id", usedToken.SessionId, "client_app", usedToken.ClientApp, "seconds_since_first_use", int64(currentTime.Sub(usedToken.UsedAt).Seconds()))

	return errRefreshTokenReused, nil
}
