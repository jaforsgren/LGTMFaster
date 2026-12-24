package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

// ErrPATMissing means a PAT account has no token to authenticate with.
var ErrPATMissing = errors.New("the account has no personal access token")

// Credentials authenticate one account's requests: an OAuth session or a personal access token.
type Credentials interface {
	// HTTPClient sends requests with the account's credentials.
	HTTPClient() *http.Client
	// Authorizer adds the account's credentials to adoclient requests.
	Authorizer() adoclient.Authorizer
	// SignInRequired reports whether the provider rejected the credentials for good.
	SignInRequired() bool
}

// Authorizer adds the session's current access token, renewed as needed, to adoclient requests.
func (s *Session) Authorizer() adoclient.Authorizer {
	return adoclient.Bearer(func(ctx context.Context) (string, error) {
		token, err := s.Token(ctx)
		return token.AccessToken, err
	})
}

// patCredentials send a personal access token the way its provider expects it: GitHub as a
// bearer token, Azure DevOps as basic auth.
type patCredentials struct {
	authorizer adoclient.Authorizer
}

func NewPATCredentials(account domain.Account) (Credentials, error) {
	if account.Token == "" {
		return nil, fmt.Errorf("%s: %w", account.Name, ErrPATMissing)
	}
	switch account.Provider {
	case domain.ProviderGitHub:
		return patCredentials{authorizer: headerAuthorizer{value: bearerPrefix + account.Token}}, nil
	case domain.ProviderAzureDevOps:
		return patCredentials{authorizer: adoclient.PAT(account.Token)}, nil
	}
	return nil, fmt.Errorf("%w: %s", ErrUnsupportedProvider, account.Provider)
}

func (c patCredentials) HTTPClient() *http.Client {
	return &http.Client{Transport: authorizingTransport{authorizer: c.authorizer, base: http.DefaultTransport}}
}

func (c patCredentials) Authorizer() adoclient.Authorizer {
	return c.authorizer
}

// SignInRequired is always false: a rejected PAT fails its requests, and the user replaces it.
func (c patCredentials) SignInRequired() bool {
	return false
}

type headerAuthorizer struct {
	value string
}

func (a headerAuthorizer) Authorize(req *http.Request) error {
	req.Header.Set(authorizationHeader, a.value)
	return nil
}

type authorizingTransport struct {
	authorizer adoclient.Authorizer
	base       http.RoundTripper
}

func (t authorizingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	authorized := req.Clone(req.Context())
	if err := t.authorizer.Authorize(authorized); err != nil {
		return nil, err
	}
	return t.base.RoundTrip(authorized)
}
