package azuredevops

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
)

// adoTestClient is an adoclient talking to handler instead of Azure DevOps.
func adoTestClient(t *testing.T, handler http.HandlerFunc) *adoclient.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return adoclient.New(testOrganization, adoclient.PAT("token"), adoclient.WithHost(srv.URL), adoclient.WithRetryDelay(0))
}

// valueList is the envelope adoclient's list endpoints answer with.
type valueList[T any] struct {
	Value []T `json:"value"`
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encoding response: %v", err)
	}
}

func decodeJSON(t *testing.T, r *http.Request, into any) {
	t.Helper()
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		t.Errorf("decoding request: %v", err)
	}
}
