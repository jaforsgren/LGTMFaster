package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// tokenExpiryLeeway renews a token this long before it expires, so it does not lapse in flight.
const tokenExpiryLeeway = 2 * time.Minute

const (
	authorizationHeader = "Authorization"
	bearerPrefix        = "Bearer "
)

// Session is one account's authenticated connection. It caches the account's access token, and
// remembers when the provider rejected the account so its requests stop until it signs in again.
type Session struct {
	accountID      string
	source         TokenSource
	mu             sync.Mutex
	cached         Token
	signInRequired atomic.Bool
	now            func() time.Time
}

func NewSession(accountID string, source TokenSource) *Session {
	return &Session{accountID: accountID, source: source, now: time.Now}
}

func (s *Session) AccountID() string {
	return s.accountID
}

// SignInRequired reports whether the provider rejected the account's credentials.
func (s *Session) SignInRequired() bool {
	return s.signInRequired.Load()
}

// Token returns the cached access token, or a new one when it is about to expire.
func (s *Session) Token(ctx context.Context) (Token, error) {
	if s.SignInRequired() {
		return Token{}, ErrSignInRequired
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cached.AccessToken != "" && !s.expiresSoon(s.cached) {
		return s.cached, nil
	}
	token, err := s.source.Token(ctx)
	if err != nil {
		if errors.Is(err, ErrSignInRequired) {
			s.signInRequired.Store(true)
		}
		return Token{}, err
	}
	s.cached = token
	return token, nil
}

// HTTPClient sends requests with the account's access token.
func (s *Session) HTTPClient() *http.Client {
	return &http.Client{Transport: &transport{session: s, base: http.DefaultTransport}}
}

func (s *Session) expiresSoon(token Token) bool {
	return !token.ExpiresAt.IsZero() && s.now().Add(tokenExpiryLeeway).After(token.ExpiresAt)
}

// invalidate drops the cached token after the provider rejected it.
func (s *Session) invalidate(rejected string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cached.AccessToken == rejected {
		s.cached = Token{}
	}
}

func (s *Session) markSignInRequired() {
	s.signInRequired.Store(true)
}

// transport adds the bearer token to each request. On a 401 it drops the cached token and, for
// safe methods only, retries once with a fresh one; a request that changes state is never sent
// twice. A token the provider keeps rejecting marks the session as needing a new sign-in.
type transport struct {
	session *Session
	base    http.RoundTripper
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := t.session.Token(req.Context())
	if err != nil {
		return nil, fmt.Errorf("account %s: %w", t.session.accountID, err)
	}

	resp, err := t.send(req, token)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		return resp, err
	}

	t.session.invalidate(token.AccessToken)
	if !isSafeToRetry(req) {
		return resp, nil
	}

	fresh, err := t.session.Token(req.Context())
	if err != nil || fresh.AccessToken == token.AccessToken {
		t.session.markSignInRequired()
		return resp, nil
	}

	drainAndClose(resp)
	retried, err := t.send(req, fresh)
	if err == nil && retried.StatusCode == http.StatusUnauthorized {
		t.session.markSignInRequired()
	}
	return retried, err
}

func (t *transport) send(req *http.Request, token Token) (*http.Response, error) {
	authorized := req.Clone(req.Context())
	if req.GetBody != nil {
		body, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		authorized.Body = body
	}
	authorized.Header.Set(authorizationHeader, bearerPrefix+token.AccessToken)
	return t.base.RoundTrip(authorized)
}

// isSafeToRetry allows only methods that cannot change anything on the server.
func isSafeToRetry(req *http.Request) bool {
	switch req.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	}
	return false
}

func drainAndClose(resp *http.Response) {
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}
