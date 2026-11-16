package cli

import (
	"errors"
	"testing"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/signin"
)

func TestNewLoginRequest_WithoutLoginStartsTheTUI(t *testing.T) {
	if _, requested, err := NewLoginRequest("", "", ""); requested || err != nil {
		t.Errorf("Expected no sign-in requested, got %v, %v", requested, err)
	}
}

func TestNewLoginRequest_AcceptsAzureWithClientIDAndTenant(t *testing.T) {
	request, requested, err := NewLoginRequest("azure", "client", "contoso.onmicrosoft.com")

	want := LoginRequest{Provider: domain.ProviderAzureDevOps, ClientID: "client", TenantID: "contoso.onmicrosoft.com"}
	if err != nil || !requested || request != want {
		t.Errorf("Expected %+v, got %+v, %v, %v", want, request, requested, err)
	}
}

func TestNewLoginRequest_AcceptsGitHubWithClientID(t *testing.T) {
	request, requested, err := NewLoginRequest("GitHub", "client", "")

	if err != nil || !requested || request.Provider != domain.ProviderGitHub || request.ClientID != "client" {
		t.Errorf("Expected a GitHub sign-in, got %+v, %v, %v", request, requested, err)
	}
}

func TestNewLoginRequest_RejectsInvalidFlags(t *testing.T) {
	cases := []struct {
		provider, clientID, tenantID string
		want                         error
	}{
		{"", "client", "", ErrLoginOptionWithoutLogin},
		{"", "", "tenant", ErrLoginOptionWithoutLogin},
		{"gitlab", "", "", signin.ErrUnknownProvider},
		{"github", "", "tenant", ErrTenantNeedsAzure},
	}
	for _, c := range cases {
		if _, _, err := NewLoginRequest(c.provider, c.clientID, c.tenantID); !errors.Is(err, c.want) {
			t.Errorf("NewLoginRequest(%q, %q, %q): expected %v, got %v", c.provider, c.clientID, c.tenantID, c.want, err)
		}
	}
}
