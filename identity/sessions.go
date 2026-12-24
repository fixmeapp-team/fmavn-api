package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	// REFRESH_TOKEN_LIFETIME is set by the contract (SessionTokens).
	REFRESH_TOKEN_LIFETIME = 30 * 24 * time.Hour

	// REFRESH_TOKEN_PREFIX makes a leaked token easy to recognise and search for.
	REFRESH_TOKEN_PREFIX = "rt_"

	REFRESH_TOKEN_BYTES = 32
)

// SessionTokens is the contract's SessionTokens schema.
type SessionTokens struct {
	AccessToken           string    `json:"access_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshToken          string    `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
}

// startSession signs the account in on one device.
func startSession(ctx context.Context, accountId uuid.UUID, sessionApp clientApp) (SessionTokens, error) {
	currentTime := date.Now(ctx).UTC().Truncate(time.Second)
	refreshToken := generateRefreshToken()
	newSession := storedSession{
		AccountID:        accountId,
		ClientApp:        sessionApp,
		RefreshTokenHash: hashRefreshToken(refreshToken),
		ExpiresAt:        currentTime.Add(REFRESH_TOKEN_LIFETIME),
	}
	if err := model.Create(ctx, &newSession); err != nil {
		return SessionTokens{}, err
	}

	return makeSessionTokens(ctx, newSession, refreshToken, currentTime)
}

func isSessionActive(checkedSession storedSession, currentTime time.Time) bool {
	return checkedSession.RevokedAt == nil && currentTime.Before(checkedSession.ExpiresAt)
}

// revokeSession signs one device out. Its tokens stop working at once.
func revokeSession(ctx context.Context, sessionId uuid.UUID) error {
	currentTime := date.Now(ctx)
	_, err := db.Exec(ctx, "update identity.sessions set revoked_at = ?, updated_at = ? where id = ? and revoked_at is null",
		currentTime, currentTime, sessionId)

	return err
}

func makeSessionTokens(ctx context.Context, activeSession storedSession, refreshToken string, currentTime time.Time) (SessionTokens, error) {
	tokenIssuer := laravel.ServicesOf[*accessTokenIssuer](ctx)
	accessToken, accessExpiresAt, err := tokenIssuer.issueAccessToken(activeSession.AccountID, activeSession.ID, currentTime)
	if err != nil {
		return SessionTokens{}, err
	}

	return SessionTokens{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: activeSession.ExpiresAt.UTC(),
	}, nil
}

func generateRefreshToken() string {
	randomBytes := make([]byte, REFRESH_TOKEN_BYTES)
	_, _ = rand.Read(randomBytes) // never fails: it stops the program instead

	return REFRESH_TOKEN_PREFIX + base64.RawURLEncoding.EncodeToString(randomBytes)
}

// hashRefreshToken is a plain SHA-256: the token is long and random, so it
// cannot be guessed from its hash, and the database can look it up.
func hashRefreshToken(refreshToken string) string {
	tokenHash := sha256.Sum256([]byte(refreshToken))

	return hex.EncodeToString(tokenHash[:])
}
