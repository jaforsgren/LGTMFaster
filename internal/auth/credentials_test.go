package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

func authorizationSent(t *testing.T, credentials Credentials) string {
	t.Helper()
	var sent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.Header.Get(authorizationHeader)
	}))
	defer server.Close()

	resp, err := credentials.HTTPClient().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	return sent
}

func TestPATCredentials_GitHubSendsABearerToken(t *testing.T) {
	credentials, err := NewPATCredentials(domain.Account{Name: "gh", Provider: domain.ProviderGitHub, Token: "ghp_secret"})
	if err != nil {
		t.Fatal(err)
	}

	if got := authorizationSent(t, credentials); got != "Bearer ghp_secret" {
		t.Errorf("expected a bearer token, got %q", got)
	}
	if credentials.SignInRequired() {
		t.Error("expected a PAT never to ask for a sign-in")
	}
}

func TestPATCredentials_AzureDevOpsSendsBasicAuthThroughBothClients(t *testing.T) {
	credentials, err := NewPATCredentials(domain.Account{Name: "ado", Provider: domain.ProviderAzureDevOps, Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte(":secret"))

	if got := authorizationSent(t, credentials); got != want {
		t.Errorf("expected basic auth on the HTTP client, got %q", got)
	}
	req := httptest.NewRequest(http.MethodGet, "https://dev.azure.com/org", nil)
	if err := credentials.Authorizer().Authorize(req); err != nil || req.Header.Get(authorizationHeader) != want {
		t.Errorf("expected basic auth from the adoclient authorizer, got %q (%v)", req.Header.Get(authorizationHeader), err)
	}
}

func TestPATCredentials_NeedATokenAndAKnownProvider(t *testing.T) {
	if _, err := NewPATCredentials(domain.Account{Name: "empty", Provider: domain.ProviderGitHub}); !errors.Is(err, ErrPATMissing) {
		t.Errorf("expected a missing token refused, got %v", err)
	}
	if _, err := NewPATCredentials(domain.Account{Name: "other", Provider: "gitlab", Token: "t"}); !errors.Is(err, ErrUnsupportedProvider) {
		t.Errorf("expected an unknown provider refused, got %v", err)
	}
}

func TestManagerCredentials_PATAccountsNeverTouchTheCredentialStore(t *testing.T) {
	store := newMemoryStore()
	manager := NewManager(store)

	credentials, err := manager.Credentials(context.Background(), domain.Account{ID: "pat-1", Auth: domain.AuthMethodPAT, Provider: domain.ProviderGitHub, Token: "ghp_secret"})
	if err != nil || credentials == nil {
		t.Fatalf("expected PAT credentials, got %v", err)
	}
	if len(store.data) != 0 {
		t.Errorf("expected nothing stored for a PAT, got %v", store.data)
	}
}

func TestManagerCredentials_OAuthAccountsConnectTheirSession(t *testing.T) {
	manager := NewManager(newMemoryStore())

	_, err := manager.Credentials(context.Background(), domain.Account{ID: "oauth-1", Auth: domain.AuthMethodOAuth, Provider: domain.ProviderGitHub})
	if !errors.Is(err, ErrUnsupportedProvider) {
		t.Errorf("expected the OAuth account to go through the provider's authenticator, got %v", err)
	}
}

func TestSessionAuthorizer_SendsTheCurrentAccessToken(t *testing.T) {
	session := NewSession("oauth-1", &sequenceSource{tokens: []Token{{AccessToken: "access"}}})
	req := httptest.NewRequest(http.MethodGet, "https://dev.azure.com/org", nil)

	if err := session.Authorizer().Authorize(req); err != nil || req.Header.Get(authorizationHeader) != "Bearer access" {
		t.Errorf("expected the session's bearer token, got %q (%v)", req.Header.Get(authorizationHeader), err)
	}
}
