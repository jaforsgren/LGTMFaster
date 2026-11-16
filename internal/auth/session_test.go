package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// recordingServer answers 401 to tokens in rejected and records every Authorization header.
type recordingServer struct {
	mu       sync.Mutex
	rejected map[string]bool
	seen     []string
}

func (s *recordingServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	header := r.Header.Get(authorizationHeader)
	s.seen = append(s.seen, header)
	if s.rejected[strings.TrimPrefix(header, bearerPrefix)] {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func newRecordingServer(t *testing.T, rejected ...string) (*recordingServer, *httptest.Server) {
	t.Helper()
	recorder := &recordingServer{rejected: map[string]bool{}}
	for _, token := range rejected {
		recorder.rejected[token] = true
	}
	server := httptest.NewServer(recorder)
	t.Cleanup(server.Close)
	return recorder, server
}

func doRequest(t *testing.T, session *Session, method, url string) (*http.Response, error) {
	t.Helper()
	req, _ := http.NewRequest(method, url, nil)
	resp, err := session.HTTPClient().Do(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	return resp, err
}

func TestSession_SendsTheBearerTokenAndCachesIt(t *testing.T) {
	recorder, server := newRecordingServer(t)
	source := &sequenceSource{tokens: []Token{{AccessToken: "token-1"}}}
	session := NewSession("account", source)

	for range 3 {
		if _, err := doRequest(t, session, http.MethodGet, server.URL); err != nil {
			t.Fatalf("Request failed: %v", err)
		}
	}

	if source.calls != 1 {
		t.Errorf("Expected the token fetched once, got %d", source.calls)
	}
	if recorder.seen[0] != "Bearer token-1" {
		t.Errorf("Expected the bearer token sent, got %q", recorder.seen[0])
	}
}

func TestSession_RenewsATokenAboutToExpire(t *testing.T) {
	_, server := newRecordingServer(t)
	now := time.Now()
	source := &sequenceSource{tokens: []Token{
		{AccessToken: "old", ExpiresAt: now.Add(time.Minute)},
		{AccessToken: "new", ExpiresAt: now.Add(time.Hour)},
	}}
	session := NewSession("account", source)

	for range 2 {
		if _, err := doRequest(t, session, http.MethodGet, server.URL); err != nil {
			t.Fatalf("Request failed: %v", err)
		}
	}

	if source.calls != 2 {
		t.Errorf("Expected the expiring token renewed, got %d fetches", source.calls)
	}
}

func TestSession_RetriesASafeRequestOnceWithAFreshToken(t *testing.T) {
	recorder, server := newRecordingServer(t, "stale")
	source := &sequenceSource{tokens: []Token{{AccessToken: "stale"}, {AccessToken: "fresh"}}}
	session := NewSession("account", source)

	resp, err := doRequest(t, session, http.MethodGet, server.URL)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected the retry to succeed, got %v, %v", resp, err)
	}
	if len(recorder.seen) != 2 || recorder.seen[1] != "Bearer fresh" {
		t.Errorf("Expected one retry with the fresh token, got %v", recorder.seen)
	}
	if session.SignInRequired() {
		t.Error("Expected the session usable after the retry")
	}
}

func TestSession_NeverRetriesARequestThatChangesState(t *testing.T) {
	recorder, server := newRecordingServer(t, "stale")
	source := &sequenceSource{tokens: []Token{{AccessToken: "stale"}, {AccessToken: "fresh"}}}
	session := NewSession("account", source)

	resp, err := doRequest(t, session, http.MethodPost, server.URL)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("Expected the 401 passed through, got %v, %v", resp, err)
	}
	if len(recorder.seen) != 1 {
		t.Errorf("Expected the POST sent once, got %d", len(recorder.seen))
	}

	if _, err := doRequest(t, session, http.MethodGet, server.URL); err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if recorder.seen[1] != "Bearer fresh" {
		t.Errorf("Expected the rejected token dropped for the next request, got %q", recorder.seen[1])
	}
}

func TestSession_RevokedTokenRequiresSignIn(t *testing.T) {
	_, server := newRecordingServer(t, "revoked")
	source := &sequenceSource{tokens: []Token{{AccessToken: "revoked"}}}
	session := NewSession("account", source)

	if resp, err := doRequest(t, session, http.MethodGet, server.URL); err != nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("Expected the 401 passed through, got %v, %v", resp, err)
	}
	if !session.SignInRequired() {
		t.Fatal("Expected a token the provider keeps rejecting to require sign-in")
	}

	if _, err := doRequest(t, session, http.MethodGet, server.URL); !errors.Is(err, ErrSignInRequired) {
		t.Errorf("Expected later requests to fail with ErrSignInRequired, got %v", err)
	}
}

func TestSession_SourceSignInErrorMarksTheSession(t *testing.T) {
	source := &sequenceSource{err: fmt.Errorf("%w: refresh token expired", ErrSignInRequired)}
	session := NewSession("account", source)

	if _, err := session.Token(context.Background()); !IsSignInRequired(err) {
		t.Fatalf("Expected ErrSignInRequired, got %v", err)
	}
	if !session.SignInRequired() {
		t.Error("Expected the session marked as needing sign-in")
	}
}

func TestSession_TransientErrorsDoNotRequireSignIn(t *testing.T) {
	source := &sequenceSource{err: errors.New("network unreachable")}
	session := NewSession("account", source)

	if _, err := session.Token(context.Background()); err == nil {
		t.Fatal("Expected the source error")
	}
	if session.SignInRequired() {
		t.Error("Expected a transient error to leave the session usable")
	}
}
