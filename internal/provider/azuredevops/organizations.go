package azuredevops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
)

const (
	profileURL       = "https://app.vssps.visualstudio.com/_apis/profile/profiles/me?api-version=7.1"
	accountsURLFmt   = "https://app.vssps.visualstudio.com/_apis/accounts?memberId=%s&api-version=7.1"
	acceptJSONHeader = "application/json"
)

// OrganizationLister finds the organizations the signed-in user belongs to.
type OrganizationLister struct {
	profileURL     string
	accountsURLFmt string
}

func NewOrganizationLister() *OrganizationLister {
	return &OrganizationLister{profileURL: profileURL, accountsURLFmt: accountsURLFmt}
}

// ListOrganizations returns the names of the user's organizations, sorted, reading the profile
// and its memberships through httpClient, which authenticates the requests.
func (l *OrganizationLister) ListOrganizations(ctx context.Context, httpClient *http.Client) ([]string, error) {
	var profile struct {
		ID string `json:"id"`
	}
	if err := getJSON(ctx, httpClient, l.profileURL, &profile); err != nil {
		return nil, fmt.Errorf("failed to read the Azure DevOps profile: %w", err)
	}
	if profile.ID == "" {
		return nil, fmt.Errorf("the Azure DevOps profile has no ID")
	}

	var accounts struct {
		Value []struct {
			AccountName string `json:"accountName"`
		} `json:"value"`
	}
	if err := getJSON(ctx, httpClient, fmt.Sprintf(l.accountsURLFmt, url.QueryEscape(profile.ID)), &accounts); err != nil {
		return nil, fmt.Errorf("failed to list Azure DevOps organizations: %w", err)
	}

	organizations := make([]string, 0, len(accounts.Value))
	for _, account := range accounts.Value {
		if account.AccountName != "" {
			organizations = append(organizations, account.AccountName)
		}
	}
	sort.Strings(organizations)
	return organizations, nil
}

func getJSON(ctx context.Context, httpClient *http.Client, requestURL string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", acceptJSONHeader)

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected response %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}
