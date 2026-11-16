package azuredevops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/identity"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/location"
)

type mockLocationClient struct {
	location.Client
	data *location.ConnectionData
	err  error
}

func (m *mockLocationClient) GetConnectionData(context.Context, location.GetConnectionDataArgs) (*location.ConnectionData, error) {
	return m.data, m.err
}

func TestGetAuthenticatedUserID_ReadsTheConnectionData(t *testing.T) {
	userID := uuid.New()
	client := &Client{locationClient: &mockLocationClient{data: &location.ConnectionData{
		AuthenticatedUser: &identity.Identity{Id: &userID},
	}}}

	got, err := client.GetAuthenticatedUserID(context.Background())
	if err != nil {
		t.Fatalf("GetAuthenticatedUserID failed: %v", err)
	}
	if got != userID.String() {
		t.Errorf("Expected user ID %s, got %s", userID, got)
	}
}

func TestGetAuthenticatedUserID_FailsWithoutAnAuthenticatedUser(t *testing.T) {
	client := &Client{locationClient: &mockLocationClient{data: &location.ConnectionData{}}}
	if _, err := client.GetAuthenticatedUserID(context.Background()); err == nil {
		t.Fatal("Expected an error when the connection data has no user")
	}
}

func TestGetAuthenticatedUserID_PropagatesErrors(t *testing.T) {
	client := &Client{locationClient: &mockLocationClient{err: fmt.Errorf("unauthorized")}}
	if _, err := client.GetAuthenticatedUserID(context.Background()); err == nil {
		t.Fatal("Expected the connection data error")
	}
}

func TestAreaClientFactory_UsesTheAreaLocationsAndTheGivenHTTPClient(t *testing.T) {
	areaID := uuid.New()
	var sawAuthorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuthorization = r.Header.Get("Authorization")
		if r.Method == http.MethodOptions {
			writeJSON(w, resourceAreasLocation)
			return
		}
		writeJSON(w, map[string]any{
			"count": 1,
			"value": []map[string]any{{"id": areaID.String(), "locationUrl": "https://area.example.com/org"}},
		})
	}))
	defer server.Close()

	httpClient := &http.Client{Transport: headerTransport{header: "Bearer test"}}
	factory, err := newAreaClientFactory(context.Background(), azuredevops.NewAnonymousConnection(server.URL), httpClient)
	if err != nil {
		t.Fatalf("newAreaClientFactory failed: %v", err)
	}

	if sawAuthorization != "Bearer test" {
		t.Errorf("Expected the resource area request sent through the given client, got %q", sawAuthorization)
	}
	if factory.locations[areaID] != "https://area.example.com/org" {
		t.Errorf("Expected the area location recorded, got %+v", factory.locations)
	}
}

func TestAreaClientFactory_FailsWhenTheAreasCannotBeRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	if _, err := newAreaClientFactory(context.Background(), azuredevops.NewAnonymousConnection(server.URL), server.Client()); err == nil {
		t.Fatal("Expected an error when the resource areas cannot be read")
	}
}

// resourceAreasLocation answers the SDK's OPTIONS lookup of where the resource areas API lives.
var resourceAreasLocation = map[string]any{
	"count": 1,
	"value": []map[string]any{{
		"id":              "e81700f7-3be2-46de-8624-2eb35882fcaa",
		"area":            "Location",
		"resourceName":    "ResourceAreas",
		"routeTemplate":   "_apis/{resource}/{areaId}",
		"resourceVersion": 1,
		"minVersion":      "1.0",
		"maxVersion":      "7.1",
		"releasedVersion": "7.1",
	}},
}

func writeJSON(w http.ResponseWriter, value any) {
	if err := json.NewEncoder(w).Encode(value); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

type headerTransport struct {
	header string
}

func (t headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", t.header)
	return http.DefaultTransport.RoundTrip(clone)
}

func TestListOrganizations_ReadsTheProfileMemberships(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"id": "member-1"})
	})
	mux.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("memberId") != "member-1" {
			t.Errorf("Expected memberId member-1, got %q", r.URL.Query().Get("memberId"))
		}
		writeJSON(w, map[string]any{"value": []map[string]string{
			{"accountName": "fabrikam"}, {"accountName": "contoso"}, {"accountName": ""},
		}})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	lister := &OrganizationLister{profileURL: server.URL + "/profile", accountsURLFmt: server.URL + "/accounts?memberId=%s"}
	organizations, err := lister.ListOrganizations(context.Background(), server.Client())
	if err != nil {
		t.Fatalf("ListOrganizations failed: %v", err)
	}
	if len(organizations) != 2 || organizations[0] != "contoso" || organizations[1] != "fabrikam" {
		t.Errorf("Expected [contoso fabrikam], got %v", organizations)
	}
}

func TestListOrganizations_FailsOnAnErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	lister := &OrganizationLister{profileURL: server.URL, accountsURLFmt: server.URL + "?memberId=%s"}
	if _, err := lister.ListOrganizations(context.Background(), server.Client()); err == nil {
		t.Fatal("Expected an error for an unauthorized profile request")
	}
}
