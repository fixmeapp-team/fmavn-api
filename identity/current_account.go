package identity

import (
	"context"
	"slices"
	"strings"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// CurrentAccount is the caller of a protected endpoint.
type CurrentAccount struct {
	ID           uuid.UUID
	SessionID    uuid.UUID
	AccountRoles []AccountRole
}

// HasRole reports whether the account may act as this role.
func (currentAccount *CurrentAccount) HasRole(wantedRole AccountRole) bool {
	return slices.Contains(currentAccount.AccountRoles, wantedRole)
}

// GetCurrentAccount returns the caller of a protected endpoint. It panics on a
// public endpoint, where nobody has checked who is calling.
func GetCurrentAccount(ctx context.Context) *CurrentAccount {
	return auth.User[CurrentAccount](ctx)
}

// AccessTokenCheck lets a request through when it has a valid access token or
// its endpoint is public. It runs on every API route, so a new endpoint is
// protected without doing anything.
type AccessTokenCheck struct{}

func (AccessTokenCheck) Handle(webRequest *web.Request, nextHandler web.Next) *web.Response {
	if isPublicEndpoint(webRequest.Route()) {
		return nextHandler(webRequest)
	}

	return auth.Via(identifyCaller).Handle(webRequest, nextHandler)
}

// sessionState is one session with what its account may do now.
type sessionState struct {
	RevokedAt     *time.Time
	DeletedAt     *time.Time
	AccountStatus accountStatus
	RoleNames     string
}

// identifyCaller checks the token first, then the session and account in the
// database, so that signing out, disabling and deleting work at once.
func identifyCaller(webRequest *web.Request) (*CurrentAccount, error) {
	bearerToken := webRequest.BearerToken()
	if bearerToken == "" {
		return nil, errUnauthenticated
	}
	tokenIssuer := laravel.ServicesOf[*accessTokenIssuer](webRequest)
	callerIdentity, err := tokenIssuer.checkAccessToken(bearerToken, date.Now(webRequest))
	if err != nil {
		return nil, err
	}

	callerState, err := db.SelectOne[sessionState](webRequest, `
		select sessions.revoked_at, accounts.deleted_at, accounts.account_status,
			array_to_string(array(
				select role_name from identity.account_roles
				where account_roles.account_id = accounts.id order by role_name
			), ',') as role_names
		from identity.sessions
		join identity.accounts on accounts.id = sessions.account_id
		where sessions.id = ? and accounts.id = ?`, callerIdentity.sessionId, callerIdentity.accountId)
	if db.IsNotFound(err) {
		return nil, errUnauthenticated
	}
	if err != nil {
		return nil, err
	}
	if callerState.RevokedAt != nil || callerState.DeletedAt != nil {
		return nil, errUnauthenticated
	}
	if callerState.AccountStatus == DISABLED_STATUS {
		return nil, errAccountDisabled
	}

	currentAccount := &CurrentAccount{ID: callerIdentity.accountId, SessionID: callerIdentity.sessionId}
	for roleName := range strings.SplitSeq(callerState.RoleNames, ",") {
		if roleName != "" {
			currentAccount.AccountRoles = append(currentAccount.AccountRoles, AccountRole(roleName))
		}
	}

	return currentAccount, nil
}
