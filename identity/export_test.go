package identity

import "github.com/golang-jwt/jwt/v5"

// Names that the tests in package identity_test need. This file is compiled
// only for tests.

type (
	StoredAccount = storedAccount
	StoredSession = storedSession
	ClientApp     = clientApp
)

var (
	StartSession       = startSession
	HashRefreshToken   = hashRefreshToken
	GenerateEncodedKey = generateEncodedKey
	PublicEndpoints    = publicEndpoints
)

// ResignToken signs what a token says with another key.
func ResignToken(tokenText string, encodedKey string) (string, error) {
	otherKey, err := parseSigningKey(encodedKey)
	if err != nil {
		return "", err
	}
	var tokenClaims accessTokenClaims
	if _, _, err := jwt.NewParser().ParseUnverified(tokenText, &tokenClaims); err != nil {
		return "", err
	}
	resignedToken := jwt.NewWithClaims(jwt.SigningMethodES256, tokenClaims)
	resignedToken.Header["kid"] = otherKey.keyId

	return resignedToken.SignedString(otherKey.privateKey)
}

// HashOtpCode returns what the database would hold for this code.
var HashOtpCode = hashOtpCode

type StoredOtpCode = storedOtpCode

var (
	RemoveEndedSessions = removeEndedSessions
	RemoveOldOtpCodes   = removeOldOtpCodes
	RemovePersonalData  = removePersonalData
)
