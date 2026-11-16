package domain

// Account is a signed-in identity at a provider. It holds no credentials: those live in the
// credential store under the account's ID. Azure DevOps accounts are scoped to one organization,
// so signing in once can create an account per organization.
type Account struct {
	ID           string
	Name         string
	Provider     ProviderType
	Username     string
	Organization string
	// TenantID is the Microsoft Entra tenant the Azure DevOps account signed in to.
	TenantID   string
	IsSelected bool
	IsPrimary  bool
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
