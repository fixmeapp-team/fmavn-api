package identity

import (
	"context"

	"go.laravel.com/console"
)

const KEY_COMMAND_NAME = "access-token:key"

// makeAccessTokenKey prints a new signing key as a line for the environment.
type makeAccessTokenKey struct{}

func (makeAccessTokenKey) Name() string { return KEY_COMMAND_NAME }
func (makeAccessTokenKey) Description() string {
	return "Print a new key for signing access tokens, as a line for .env"
}

func (makeAccessTokenKey) Run(ctx context.Context, commandConsole *console.Console) error {
	encodedKey, err := generateEncodedKey()
	if err != nil {
		return err
	}
	commandConsole.Line(SIGNING_KEY_VARIABLE + "=" + encodedKey)

	return nil
}
