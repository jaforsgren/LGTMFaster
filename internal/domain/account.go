package domain

// AuthMethod is how an account authenticates: with a personal access token the user pasted, or
// with an OAuth sign-in in the browser.
type AuthMethod string

const (
	AuthMethodPAT   AuthMethod = "pat"
	AuthMethodOAuth AuthMethod = "oauth"
)

// Account is an identity at a provider. A PAT account carries its token, kept in pats.yaml; an
// OAuth account holds no credentials, which live in the credential store under its ID. Azure
// DevOps accounts are scoped to one organization, so signing in once can create an account per
// organization.
type Account struct {
	ID       string
	Name     string
	Auth     AuthMethod
	Provider ProviderType
	// Token is the personal access token of a PAT account; empty for OAuth.
	Token        string
	Username     string
	Organization string
	// TenantID is the Microsoft Entra tenant an OAuth Azure DevOps account signed in to.
	TenantID   string
	IsSelected bool
	IsPrimary  bool
}

// IsOAuth reports whether the account signs in through the browser rather than with a PAT.
func (a Account) IsOAuth() bool {
	return a.Auth == AuthMethodOAuth
}

// AccountStatus is how far an account's credentials got this session.
type AccountStatus string

const (
	AccountStatusInactive    AccountStatus = "inactive"
	AccountStatusConnecting  AccountStatus = "connecting"
	AccountStatusConnected   AccountStatus = "connected"
	AccountStatusNeedsSignIn AccountStatus = "needs_sign_in"
	AccountStatusUnavailable AccountStatus = "unavailable"
)

// DisplayName is the provider's product name, for showing to the user.
func (p ProviderType) DisplayName() string {
	switch p {
	case ProviderGitHub:
		return "GitHub"
	case ProviderAzureDevOps:
		return "Azure DevOps"
	}
	return string(p)
}

// DisplayName is the authentication method's name, for showing to the user.
func (m AuthMethod) DisplayName() string {
	if m == AuthMethodOAuth {
		return "OAuth"
	}
	return "PAT"
}
