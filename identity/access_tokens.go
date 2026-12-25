package identity

import (
	"crypto/ecdsa"
	"errors"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

// ACCESS_TOKEN_LIFETIME is set by the contract (SessionTokens).
const ACCESS_TOKEN_LIFETIME = 15 * time.Minute

// accessTokenIssuer signs access tokens and checks the ones that come back
// (ADR 0003).
type accessTokenIssuer struct {
	currentKey     signingKey
	acceptedKeyMap map[string]*ecdsa.PublicKey
}

// accessTokenClaims is everything a token says: anyone who holds the token can
// read it, so it must never hold personal data.
type accessTokenClaims struct {
	SessionId string `json:"sid"`
	jwt.RegisteredClaims
}

// tokenIdentity names the session a valid token belongs to.
type tokenIdentity struct {
	accountId uuid.UUID
	sessionId uuid.UUID
}

func (tokenIssuer *accessTokenIssuer) issueAccessToken(accountId, sessionId uuid.UUID, issuedAt time.Time) (tokenText string, expiresAt time.Time, err error) {
	// JWT times are whole seconds; the caller gets exactly the time in the token.
	issuedAt = issuedAt.UTC().Truncate(time.Second)
	expiresAt = issuedAt.Add(ACCESS_TOKEN_LIFETIME)

	unsignedToken := jwt.NewWithClaims(jwt.SigningMethodES256, accessTokenClaims{
		SessionId: sessionId.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   accountId.String(),
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	})
	unsignedToken.Header["kid"] = tokenIssuer.currentKey.keyId
	tokenText, err = unsignedToken.SignedString(tokenIssuer.currentKey.privateKey)

	return tokenText, expiresAt, err
}

// checkAccessToken returns errTokenExpired for a genuine token that is too
// old, and errUnauthenticated for everything else that is wrong with it.
func (tokenIssuer *accessTokenIssuer) checkAccessToken(tokenText string, currentTime time.Time) (tokenIdentity, error) {
	var tokenClaims accessTokenClaims
	_, err := jwt.ParseWithClaims(tokenText, &tokenClaims, tokenIssuer.findAcceptedKey,
		jwt.WithValidMethods([]string{jwt.SigningMethodES256.Alg()}),
		jwt.WithStrictDecoding(),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return currentTime }),
	)
	if errors.Is(err, jwt.ErrTokenExpired) {
		return tokenIdentity{}, errTokenExpired
	}
	if err != nil {
		return tokenIdentity{}, errUnauthenticated
	}

	accountId, accountError := uuid.Parse(tokenClaims.Subject)
	sessionId, sessionError := uuid.Parse(tokenClaims.SessionId)
	if accountError != nil || sessionError != nil {
		return tokenIdentity{}, errUnauthenticated
	}

	return tokenIdentity{accountId: accountId, sessionId: sessionId}, nil
}

func (tokenIssuer *accessTokenIssuer) findAcceptedKey(parsedToken *jwt.Token) (any, error) {
	keyId, _ := parsedToken.Header["kid"].(string)
	acceptedKey, isAccepted := tokenIssuer.acceptedKeyMap[keyId]
	if !isAccepted {
		return nil, errors.New("unknown key id")
	}

	return acceptedKey, nil
}
