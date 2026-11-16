package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
	"golang.org/x/oauth2"
)

const (
	testClientID     = "test-client-id"
	testAccessToken  = "gho_testAccessToken"
	testRefreshToken = "ghr_testRefreshToken"
	testUserCode     = "WDJB-MJHT"
)

// fakeGitHub serves the device code, token and user endpoints. tokenResponses are returned in
// order, the last one repeating.
type fakeGitHub struct {
	mu             sync.Mutex
	tokenResponses []map[string]any
	tokenCalls     int
	lastGrantType  string
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/login/device/code":
		writeJSON(w, map[string]any{
			"device_code":      "device-code",
			"user_code":        testUserCode,
			"verification_uri": "https://github.com/login/device",
			"expires_in":       900,
			"interval":         1,
		})
	case "/login/oauth/access_token":
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.lastGrantType = r.PostForm.Get("grant_type")
		response := f.tokenResponses[min(f.tokenCalls, len(f.tokenResponses)-1)]
		f.tokenCalls++
		f.mu.Unlock()
		writeJSON(w, response)
	case "/user":
		if r.Header.Get(authorizationHeader) != bearerPrefix+testAccessToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		writeJSON(w, map[string]string{"login": "octocat", "name": "The Octocat"})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	if err := json.NewEncoder(w).Encode(value); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func newTestGitHubAuthenticator(t *testing.T, responses ...map[string]any) (*GitHubAuthenticator, *memoryStore, *fakeGitHub) {
	t.Helper()
	fake := &fakeGitHub{tokenResponses: responses}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)

	store := newMemoryStore()
	authenticator := NewGitHubAuthenticator(testClientID, store)
	authenticator.config.Endpoint = oauth2.Endpoint{
		DeviceAuthURL: server.URL + "/login/device/code",
		TokenURL:      server.URL + "/login/oauth/access_token",
		AuthStyle:     oauth2.AuthStyleInParams,
	}
	authenticator.userURL = server.URL + "/user"
	authenticator.httpClient = server.Client()
	return authenticator, store, fake
}

func accessTokenResponse() map[string]any {
	return map[string]any{"access_token": testAccessToken, "token_type": "bearer", "scope": "repo"}
}

func TestGitHubLogin_ShowsTheDeviceCodeAndStoresTheToken(t *testing.T) {
	authenticator, store, _ := newTestGitHubAuthenticator(t,
		map[string]any{"error": "authorization_pending"}, accessTokenResponse())

	login, err := authenticator.StartLogin(context.Background(), "account-1", LoginOptions{})
	if err != nil {
		t.Fatalf("StartLogin failed: %v", err)
	}
	code := login.DeviceCode()
	if code.UserCode != testUserCode || code.VerificationURL != "https://github.com/login/device" {
		t.Errorf("Unexpected device code %+v", code)
	}

	identity, err := login.Wait(context.Background())
	if err != nil {
		t.Fatalf("Wait failed: %v", err)
	}
	if identity.Username != "octocat" || identity.DisplayName != "The Octocat" {
		t.Errorf("Unexpected identity %+v", identity)
	}

	token, err := authenticator.TokenSource(domain.Account{ID: "account-1"}).Token(context.Background())
	if err != nil || token.AccessToken != testAccessToken {
		t.Fatalf("Expected the stored token, got %+v, %v", token, err)
	}
	if _, err := store.Load("account-2"); !errors.Is(err, ErrCredentialsNotFound) {
		t.Error("Expected nothing stored under other accounts")
	}
}

func TestGitHubLogin_Denied(t *testing.T) {
	authenticator, _, _ := newTestGitHubAuthenticator(t, map[string]any{"error": gitHubErrAccessDenied})
	login, _ := authenticator.StartLogin(context.Background(), "account-1", LoginOptions{})
	if _, err := login.Wait(context.Background()); !errors.Is(err, ErrLoginDenied) {
		t.Fatalf("Expected ErrLoginDenied, got %v", err)
	}
}

func TestGitHubLogin_Expired(t *testing.T) {
	authenticator, _, _ := newTestGitHubAuthenticator(t, map[string]any{"error": gitHubErrExpiredToken})
	login, _ := authenticator.StartLogin(context.Background(), "account-1", LoginOptions{})
	if _, err := login.Wait(context.Background()); !errors.Is(err, ErrLoginExpired) {
		t.Fatalf("Expected ErrLoginExpired, got %v", err)
	}
}

func TestGitHubLogin_CancelStopsPollingWithoutStoringAnything(t *testing.T) {
	authenticator, store, _ := newTestGitHubAuthenticator(t, map[string]any{"error": "authorization_pending"})
	login, _ := authenticator.StartLogin(context.Background(), "account-1", LoginOptions{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := login.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Expected context.Canceled, got %v", err)
	}
	if _, err := store.Load("account-1"); !errors.Is(err, ErrCredentialsNotFound) {
		t.Error("Expected no credentials stored for a cancelled login")
	}
}

func TestGitHubLogin_RequiresAClientID(t *testing.T) {
	authenticator := NewGitHubAuthenticator("", newMemoryStore())
	if _, err := authenticator.StartLogin(context.Background(), "account-1", LoginOptions{}); !errors.Is(err, ErrClientIDMissing) {
		t.Fatalf("Expected ErrClientIDMissing, got %v", err)
	}
}

func storeGitHubToken(t *testing.T, store *memoryStore, accountID string, token *oauth2.Token) {
	t.Helper()
	data, _ := json.Marshal(token)
	if err := store.Save(accountID, data); err != nil {
		t.Fatalf("Failed to store the GitHub token: %v", err)
	}
}

func TestGitHubTokenSource_RefreshesAndStoresTheRotatedToken(t *testing.T) {
	authenticator, store, fake := newTestGitHubAuthenticator(t, map[string]any{
		"access_token": "gho_refreshed", "refresh_token": "ghr_rotated", "expires_in": 28800, "token_type": "bearer",
	})
	storeGitHubToken(t, store, "account-1", &oauth2.Token{
		AccessToken: testAccessToken, RefreshToken: testRefreshToken, Expiry: time.Now().Add(-time.Minute),
	})

	token, err := authenticator.TokenSource(domain.Account{ID: "account-1"}).Token(context.Background())
	if err != nil || token.AccessToken != "gho_refreshed" {
		t.Fatalf("Expected the refreshed token, got %+v, %v", token, err)
	}
	if fake.lastGrantType != "refresh_token" {
		t.Errorf("Expected a refresh_token grant, got %q", fake.lastGrantType)
	}

	stored, _ := authenticator.loadToken("account-1")
	if stored.RefreshToken != "ghr_rotated" {
		t.Errorf("Expected the rotated refresh token stored, got %q", stored.RefreshToken)
	}
}

func TestGitHubTokenSource_RevokedRefreshTokenRequiresSignIn(t *testing.T) {
	authenticator, store, _ := newTestGitHubAuthenticator(t, map[string]any{"error": gitHubErrBadRefreshToken})
	storeGitHubToken(t, store, "account-1", &oauth2.Token{
		AccessToken: testAccessToken, RefreshToken: testRefreshToken, Expiry: time.Now().Add(-time.Minute),
	})

	_, err := authenticator.TokenSource(domain.Account{ID: "account-1"}).Token(context.Background())
	if !IsSignInRequired(err) {
		t.Fatalf("Expected ErrSignInRequired, got %v", err)
	}
}

func TestGitHubTokenSource_ExpiredWithoutRefreshTokenRequiresSignIn(t *testing.T) {
	authenticator, store, _ := newTestGitHubAuthenticator(t, accessTokenResponse())
	storeGitHubToken(t, store, "account-1", &oauth2.Token{AccessToken: testAccessToken, Expiry: time.Now().Add(-time.Minute)})

	_, err := authenticator.TokenSource(domain.Account{ID: "account-1"}).Token(context.Background())
	if !IsSignInRequired(err) {
		t.Fatalf("Expected ErrSignInRequired, got %v", err)
	}
}

func TestGitHubTokenSource_MissingCredentialsRequireSignIn(t *testing.T) {
	authenticator, _, _ := newTestGitHubAuthenticator(t, accessTokenResponse())
	_, err := authenticator.TokenSource(domain.Account{ID: "never-signed-in"}).Token(context.Background())
	if !IsSignInRequired(err) {
		t.Fatalf("Expected ErrSignInRequired, got %v", err)
	}
}

func TestGitHubLogin_NeverLogsTokens(t *testing.T) {
	logger.EnsureInit()
	authenticator, _, _ := newTestGitHubAuthenticator(t, accessTokenResponse())
	login, _ := authenticator.StartLogin(context.Background(), "account-1", LoginOptions{})
	if _, err := login.Wait(context.Background()); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}
	session := NewSession("account-1", authenticator.TokenSource(domain.Account{ID: "account-1"}))
	if _, err := session.Token(context.Background()); err != nil {
		t.Fatalf("Token failed: %v", err)
	}

	for _, entry := range logger.GetLogs() {
		if strings.Contains(entry.Message, testAccessToken) {
			t.Fatalf("Token found in log entry %q", entry.Message)
		}
	}
}
