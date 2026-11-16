// Package cli runs the command-line sign-in: it prints the device code and verification link,
// waits for the browser authorization and saves the accounts it creates.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/johanforsgren/lgtmfaster/internal/auth"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/signin"
)

const (
	organizationSeparator = ","
	expiryTimeLayout      = "15:04"
)

var ErrInvalidOrganizationChoice = errors.New("invalid organization choice")

// OrganizationLister finds the Azure DevOps organizations a new sign-in can use.
type OrganizationLister interface {
	ListOrganizations(ctx context.Context, httpClient *http.Client) ([]string, error)
}

// Repository is the part of domain.Repository a sign-in needs.
type Repository interface {
	ListAccounts() ([]domain.Account, error)
	SaveAccount(account domain.Account) error
	GetSettings() (domain.Settings, error)
	SaveSettings(settings domain.Settings) error
}

// Login signs a new account in from the command line. Authenticator must already use the
// request's client ID. In answers the organization prompt.
type Login struct {
	Authenticator signin.Authenticator
	Repository    Repository
	Organizations OrganizationLister
	In            io.Reader
	Out           io.Writer
}

// Run signs in as request asks. A client ID given on the command line is saved in the settings,
// since the account's refresh token only works with the OAuth application that issued it.
func (l Login) Run(ctx context.Context, request LoginRequest) error {
	provider := request.Provider
	accountID := uuid.New().String()
	login, err := l.Authenticator.StartLogin(ctx, provider, accountID, auth.LoginOptions{TenantID: request.TenantID})
	if err != nil {
		return err
	}
	l.printDeviceCode(provider, login.DeviceCode())

	identity, err := login.Wait(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(l.Out, "Signed in to %s as %s\n", provider.DisplayName(), identity.Username)

	saved, err := l.saveAccounts(ctx, provider, accountID, identity)
	if err != nil {
		l.discardCredentials(accountID)
		return err
	}
	for _, account := range saved {
		if account.updated {
			fmt.Fprintf(l.Out, "Signed account %s in again\n", account.name)
			continue
		}
		fmt.Fprintf(l.Out, "Added account %s\n", account.name)
	}
	if request.ClientID == "" {
		return nil
	}
	return l.rememberClientID(provider, request.ClientID)
}

func (l Login) rememberClientID(provider domain.ProviderType, clientID string) error {
	settings, err := l.Repository.GetSettings()
	if err != nil {
		return fmt.Errorf("failed to read the settings: %w", err)
	}
	if err := l.Repository.SaveSettings(settings.WithClientID(provider, clientID)); err != nil {
		return fmt.Errorf("failed to save the client ID in the settings: %w", err)
	}
	fmt.Fprintf(l.Out, "Saved the client ID for %s sign-ins in the settings\n", provider.DisplayName())
	return nil
}

func (l Login) printDeviceCode(provider domain.ProviderType, code auth.DeviceCode) {
	fmt.Fprintf(l.Out, "To sign in to %s, open %s and enter the code:\n\n    %s\n\n", provider.DisplayName(), code.VerificationURL, code.UserCode)
	if code.ExpiresAt.IsZero() {
		fmt.Fprintln(l.Out, "Waiting for authorization...")
		return
	}
	fmt.Fprintf(l.Out, "Waiting for authorization (the code expires at %s)...\n", code.ExpiresAt.Local().Format(expiryTimeLayout))
}

func (l Login) saveAccounts(ctx context.Context, provider domain.ProviderType, accountID string, identity auth.Identity) ([]savedAccount, error) {
	var organizations []string
	if provider == domain.ProviderAzureDevOps {
		var err error
		if organizations, err = l.chooseOrganizations(ctx, accountID, identity); err != nil {
			return nil, err
		}
	}

	configured, err := l.Repository.ListAccounts()
	if err != nil {
		return nil, fmt.Errorf("failed to read the configured accounts: %w", err)
	}
	accounts, err := signin.NewAccounts(l.Authenticator, configured, provider, accountID, identity, organizations)
	if err != nil {
		return nil, err
	}
	if _, err := signin.SaveAccounts(l.Repository, l.Authenticator, configured, accounts); err != nil {
		return nil, fmt.Errorf("failed to save the accounts: %w", err)
	}
	return describeSaved(accounts, configured), nil
}

// savedAccount is how a signed-in account was stored: a new one, or a configured one that took
// over the credentials.
type savedAccount struct {
	name    string
	updated bool
}

func describeSaved(accounts, configured []domain.Account) []savedAccount {
	saved := make([]savedAccount, 0, len(accounts))
	for _, account := range accounts {
		if existing := signin.FindMatchingAccount(configured, account); existing != nil {
			saved = append(saved, savedAccount{name: existing.Name, updated: true})
			continue
		}
		saved = append(saved, savedAccount{name: account.Name})
	}
	return saved
}

func (l Login) chooseOrganizations(ctx context.Context, accountID string, identity auth.Identity) ([]string, error) {
	session, err := l.Authenticator.Connect(ctx, domain.Account{ID: accountID, Provider: domain.ProviderAzureDevOps, TenantID: identity.TenantID})
	if err != nil {
		return nil, err
	}
	organizations, err := l.Organizations.ListOrganizations(ctx, session.HTTPClient())
	if err != nil {
		fmt.Fprintf(l.Out, "Could not list your organizations: %v\n", err)
	}

	input := newLineReader(l.In)
	if len(organizations) == 0 {
		return promptOrganizationName(ctx, l.Out, input)
	}
	return promptOrganizationChoice(ctx, l.Out, input, organizations)
}

func promptOrganizationName(ctx context.Context, out io.Writer, input lineReader) ([]string, error) {
	for {
		fmt.Fprint(out, "Organization name: ")
		line, ok, err := input.next(ctx)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, signin.ErrNoOrganization
		}
		if name := strings.TrimSpace(line); name != "" {
			return []string{name}, nil
		}
	}
}

// promptOrganizationChoice lists the organizations and reads which to add; an empty answer adds
// all of them.
func promptOrganizationChoice(ctx context.Context, out io.Writer, input lineReader, organizations []string) ([]string, error) {
	fmt.Fprintln(out, "Organizations:")
	for i, organization := range organizations {
		fmt.Fprintf(out, "  %d) %s\n", i+1, organization)
	}
	for {
		fmt.Fprint(out, "Add which (numbers separated by commas, enter for all): ")
		line, ok, err := input.next(ctx)
		if err != nil {
			return nil, err
		}
		if !ok {
			return organizations, nil
		}
		chosen, err := parseOrganizationChoice(line, organizations)
		if err == nil {
			return chosen, nil
		}
		fmt.Fprintln(out, err)
	}
}

func parseOrganizationChoice(answer string, organizations []string) ([]string, error) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return organizations, nil
	}
	seen := make(map[int]bool)
	var chosen []string
	for field := range strings.SplitSeq(answer, organizationSeparator) {
		number, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil || number < 1 || number > len(organizations) {
			return nil, fmt.Errorf("%w: %q, pick numbers from 1 to %d", ErrInvalidOrganizationChoice, strings.TrimSpace(field), len(organizations))
		}
		if !seen[number] {
			seen[number] = true
			chosen = append(chosen, organizations[number-1])
		}
	}
	return chosen, nil
}

func (l Login) discardCredentials(accountID string) {
	if err := l.Authenticator.RemoveCredentials(accountID); err != nil {
		fmt.Fprintf(l.Out, "Could not remove the unused credentials: %v\n", err)
	}
}
