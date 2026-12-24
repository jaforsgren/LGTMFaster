// Package signintest provides an in-memory signin.Authenticator for tests.
package signintest

import (
	"context"
	"fmt"
	"sync"

	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

const (
	VerificationURL = "https://github.com/login/device"
	UserCode        = "ABCD-1234"
	Username        = "octocat"
	TenantID        = "tenant-1"
)

// Authenticator keeps credentials in memory. A login completes at once unless it is blocked, in
// which case it waits for cancellation.
type Authenticator struct {
	mu          sync.Mutex
	credentials map[string]string
	identity    auth.Identity
	loginErr    error
	block       bool
	connectErrs map[string]error
	logins      int
}

func NewAuthenticator() *Authenticator {
	return &Authenticator{
		credentials: map[string]string{},
		connectErrs: map[string]error{},
		identity:    auth.Identity{Username: Username, TenantID: TenantID},
	}
}

func (a *Authenticator) StartLogin(_ context.Context, _ domain.ProviderType, accountID string, _ auth.LoginOptions) (auth.Login, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.logins++
	return &login{authenticator: a, accountID: accountID}, nil
}

func (a *Authenticator) Connect(_ context.Context, account domain.Account) (*auth.Session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.connectErrs[account.ID]; err != nil {
		return nil, err
	}
	token, ok := a.credentials[account.ID]
	if !ok {
		return nil, fmt.Errorf("%w: no credentials", auth.ErrSignInRequired)
	}
	return auth.NewSession(account.ID, staticTokenSource(token)), nil
}

// Credentials connects a PAT account from its token and an OAuth account as Connect does.
func (a *Authenticator) Credentials(ctx context.Context, account domain.Account) (auth.Credentials, error) {
	if !account.IsOAuth() {
		return auth.NewPATCredentials(account)
	}
	session, err := a.Connect(ctx, account)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (a *Authenticator) CopyCredentials(fromAccountID, toAccountID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	token, ok := a.credentials[fromAccountID]
	if !ok {
		return auth.ErrCredentialsNotFound
	}
	a.credentials[toAccountID] = token
	return nil
}

func (a *Authenticator) RemoveCredentials(accountID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.credentials, accountID)
	return nil
}

// Store gives the account credentials, as a completed sign-in does.
func (a *Authenticator) Store(accountID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.credentials[accountID] = "token-" + accountID
}

func (a *Authenticator) HasCredentials(accountID string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.credentials[accountID]
	return ok
}

func (a *Authenticator) CredentialCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.credentials)
}

// SetBlock makes logins wait for cancellation instead of completing.
func (a *Authenticator) SetBlock(block bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.block = block
}

// SetLoginErr makes logins fail with err; nil lets them succeed again.
func (a *Authenticator) SetLoginErr(err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.loginErr = err
}

func (a *Authenticator) SetConnectErr(accountID string, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.connectErrs[accountID] = err
}

func (a *Authenticator) Logins() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.logins
}

type login struct {
	authenticator *Authenticator
	accountID     string
}

func (l *login) DeviceCode() auth.DeviceCode {
	return auth.DeviceCode{VerificationURL: VerificationURL, UserCode: UserCode}
}

func (l *login) Wait(ctx context.Context) (auth.Identity, error) {
	a := l.authenticator
	a.mu.Lock()
	block, identity, err := a.block, a.identity, a.loginErr
	a.mu.Unlock()
	if block {
		<-ctx.Done()
		return auth.Identity{}, ctx.Err()
	}
	if err != nil {
		return auth.Identity{}, err
	}
	a.Store(l.accountID)
	return identity, nil
}

type staticTokenSource string

func (s staticTokenSource) Token(context.Context) (auth.Token, error) {
	return auth.Token{AccessToken: string(s)}, nil
}
