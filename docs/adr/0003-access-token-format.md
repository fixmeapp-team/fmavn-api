# 0003. Access tokens are ES256 JWTs, checked against the session on every request

- **Status**: Accepted
- **Date**: 2026-12-24
- **Tickets**: FMA-63

## Context

- The contract (`v0.1.0`) fixes what the apps see: a JWT access token valid for 15 minutes, and an opaque refresh token valid for 30 days. It leaves the signature, the content and the library to the API.
- Signing out, disabling an account and deleting one must work at once, not up to 15 minutes later.
- Laravel for Go has request guards for bearer tokens, but no JWT support.
- The signing key must be replaceable, after a leak or as routine, without signing everyone out.

## Options

How a token is signed:

1. **HS256**, one shared secret: small and fast; whoever can check a token can also make one, so the secret could never be given to another service.
2. **ES256**, a P-256 key pair: another service (such as the realtime channel) can check tokens with the public key alone; short signatures; supported everywhere.
3. **RS256**: the same benefits as ES256, with keys and tokens several times larger.
4. **EdDSA (Ed25519)**: like ES256 and simpler; fewer tools and gateways support it.

How the API knows that a token still counts:

1. **Trust the token until it expires**: no database query; signing out takes up to 15 minutes to work, which breaks the contract.
2. **Read the session and account on every request**: one query by primary key; every change works at once.

Library: `github.com/golang-jwt/jwt/v5` is the most used Go library for JWT, is maintained and has no dependencies. Writing our own parser would be a risk without a benefit.

**Recommendation**: ES256, with the session read on every request, using `golang-jwt/jwt/v5`.

## Decision

We will sign access tokens with **ES256** using **`github.com/golang-jwt/jwt/v5`**, version pinned in `go.mod`.

- **Content**: `sub` (account id), `sid` (session id), `iat` and `exp`. Nothing else: anyone who holds a token can read it.
- **Checking**: only ES256 is accepted, whatever the token says about itself. Then one query reads the session, the account and its roles. Roles are never in the token, so a new role works at once too.
- **Key**: `ACCESS_TOKEN_KEY` holds a P-256 private key (PKCS #8, base64, one line). `go run . access-token:key` makes one. The API does not start without it, except with `APP_ENV=local` or `testing`, where it makes a temporary key.
- **Key id**: every token names its key in the `kid` header. The id is made from the public key, so there is nothing to configure.
- **Refresh token**: 32 random bytes with the prefix `rt_`. The database holds only its SHA-256 hash.

### Replacing the key

1. Make a new key: `APP_ENV=local go run . access-token:key`.
2. Put the new key in `ACCESS_TOKEN_KEY`, and the old one in `ACCESS_TOKEN_PREVIOUS_KEYS` (separate several with commas). Deploy.
3. After 15 minutes no token of the old key is valid any more: remove it from `ACCESS_TOKEN_PREVIOUS_KEYS` and deploy.

While step 2 rolls out over several servers, one that still runs with the old settings rejects tokens of the new key. To avoid that, first deploy the new key in `ACCESS_TOKEN_PREVIOUS_KEYS`, then swap the two.

**After a leak**, skip `ACCESS_TOKEN_PREVIOUS_KEYS`: replace the key and deploy. All access tokens stop working at once. Nobody is signed out, because the apps get new ones with their refresh token, which does not depend on this key.

## Consequences

- Another service can check a signature with the public key, but must still ask the API whether the session is active.
- Every protected request costs one extra query. If that becomes a problem, a short cache is possible, at the price of a delay after signing out. That would be a new ADR.
- All servers of one environment must have the same key. Different environments must have different keys, or a token of one would pass the signature check of the other.
- The key is a secret: it belongs in the platform's secret store, never in the repository.
