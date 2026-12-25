package identity

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"

	"go.laravel.com/config"
)

const (
	SIGNING_KEY_VARIABLE   = "ACCESS_TOKEN_KEY"
	PREVIOUS_KEYS_VARIABLE = "ACCESS_TOKEN_PREVIOUS_KEYS"
)

// signingKey is a P-256 key and the id that tokens carry in their header. The
// id is made from the public key, so there is nothing extra to configure.
type signingKey struct {
	keyId      string
	privateKey *ecdsa.PrivateKey
}

// loadAccessTokenKeys reads the key that signs new tokens and the older keys
// whose tokens are still accepted (ADR 0003). Only a developer's machine and
// tests may run without a key; they get one that lasts until the next start.
func loadAccessTokenKeys(appEnv *config.Env, environmentName config.Environment) (*accessTokenIssuer, error) {
	currentKey, err := loadCurrentKey(appEnv.String(SIGNING_KEY_VARIABLE, ""), environmentName)
	if err != nil {
		return nil, err
	}

	acceptedKeyMap := map[string]*ecdsa.PublicKey{currentKey.keyId: &currentKey.privateKey.PublicKey}
	for _, encodedKey := range appEnv.List(PREVIOUS_KEYS_VARIABLE) {
		previousKey, err := parseSigningKey(encodedKey)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", PREVIOUS_KEYS_VARIABLE, err)
		}
		acceptedKeyMap[previousKey.keyId] = &previousKey.privateKey.PublicKey
	}

	return &accessTokenIssuer{currentKey: currentKey, acceptedKeyMap: acceptedKeyMap}, nil
}

func loadCurrentKey(encodedKey string, environmentName config.Environment) (signingKey, error) {
	if encodedKey != "" {
		currentKey, err := parseSigningKey(encodedKey)
		if err != nil {
			return signingKey{}, fmt.Errorf("%s: %w", SIGNING_KEY_VARIABLE, err)
		}

		return currentKey, nil
	}

	if environmentName != config.Local && environmentName != config.Testing {
		return signingKey{}, fmt.Errorf(
			"%s is not set, and APP_ENV is %q: create a key with `APP_ENV=local go run . %s` (README)",
			SIGNING_KEY_VARIABLE, environmentName, KEY_COMMAND_NAME,
		)
	}

	encodedKey, err := generateEncodedKey()
	if err != nil {
		return signingKey{}, err
	}

	return parseSigningKey(encodedKey)
}

// generateEncodedKey makes a new key in the form the environment holds: the
// PKCS #8 bytes in base64, on one line.
func generateEncodedKey() (string, error) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", err
	}
	keyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(keyBytes), nil
}

// parseSigningKey never puts the key itself in an error.
func parseSigningKey(encodedKey string) (signingKey, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil {
		return signingKey{}, errors.New("the key is not valid base64")
	}
	parsedKey, err := x509.ParsePKCS8PrivateKey(keyBytes)
	if err != nil {
		return signingKey{}, errors.New("the key is not a PKCS #8 private key")
	}
	privateKey, isEcdsa := parsedKey.(*ecdsa.PrivateKey)
	if !isEcdsa || privateKey.Curve != elliptic.P256() {
		return signingKey{}, errors.New("the key is not an ECDSA P-256 key")
	}
	publicBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return signingKey{}, err
	}
	publicHash := sha256.Sum256(publicBytes)

	return signingKey{keyId: base64.RawURLEncoding.EncodeToString(publicHash[:12]), privateKey: privateKey}, nil
}
