package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/AzureAD/microsoft-authentication-library-for-go/apps/cache"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

type fakeCacheData struct {
	data []byte
}

func (f *fakeCacheData) Marshal() ([]byte, error) {
	return f.data, nil
}

func (f *fakeCacheData) Unmarshal(data []byte) error {
	f.data = data
	return nil
}

func TestMSALCache_PersistsPerAccount(t *testing.T) {
	store := newMemoryStore()
	first := &msalCache{accountID: "account-1", store: store}
	second := &msalCache{accountID: "account-2", store: store}

	if err := first.Export(context.Background(), &fakeCacheData{data: []byte("cache-1")}, cache.ExportHints{}); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	restored := &fakeCacheData{}
	if err := first.Replace(context.Background(), restored, cache.ReplaceHints{}); err != nil || string(restored.data) != "cache-1" {
		t.Fatalf("Expected the account's cache restored, got %q, %v", restored.data, err)
	}

	empty := &fakeCacheData{}
	if err := second.Replace(context.Background(), empty, cache.ReplaceHints{}); err != nil || empty.data != nil {
		t.Fatalf("Expected nothing for another account, got %q, %v", empty.data, err)
	}
}

func TestMSALCache_HonoursCancellation(t *testing.T) {
	msal := &msalCache{accountID: "account-1", store: newMemoryStore()}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := msal.Replace(ctx, &fakeCacheData{}, cache.ReplaceHints{}); !errors.Is(err, context.Canceled) {
		t.Errorf("Expected Replace to stop on a cancelled context, got %v", err)
	}
	if err := msal.Export(ctx, &fakeCacheData{}, cache.ExportHints{}); !errors.Is(err, context.Canceled) {
		t.Errorf("Expected Export to stop on a cancelled context, got %v", err)
	}
}

func TestAzureTokenSource_WithoutACachedSignInRequiresSignIn(t *testing.T) {
	authenticator := NewAzureAuthenticator(testClientID, "", newMemoryStore())
	_, err := authenticator.TokenSource(domain.Account{ID: "account-1"}).Token(context.Background())
	if !IsSignInRequired(err) {
		t.Fatalf("Expected ErrSignInRequired, got %v", err)
	}
}

func TestAzureAuthenticator_RequiresAClientID(t *testing.T) {
	authenticator := NewAzureAuthenticator("", "", newMemoryStore())
	if _, err := authenticator.StartLogin(context.Background(), "account-1", LoginOptions{}); !errors.Is(err, ErrClientIDMissing) {
		t.Fatalf("Expected ErrClientIDMissing, got %v", err)
	}
}

func TestDescribeEntraError(t *testing.T) {
	tests := []struct {
		message string
		want    error
	}{
		{`{"error":"authorization_declined"}`, ErrLoginDenied},
		{`{"error":"expired_token"}`, ErrLoginExpired},
		{`{"error":"invalid_grant","error_description":"AADSTS700082: refresh token expired"}`, ErrSignInRequired},
		{`{"error":"interaction_required"}`, ErrSignInRequired},
	}
	for _, tt := range tests {
		if got := describeEntraError(errors.New(tt.message)); !errors.Is(got, tt.want) {
			t.Errorf("describeEntraError(%s) = %v, want %v", tt.message, got, tt.want)
		}
	}

	transient := errors.New("dial tcp: connection refused")
	if got := describeEntraError(transient); got != transient {
		t.Errorf("Expected a network error passed through, got %v", got)
	}
}
