package azuredevops

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

func testThreadComment(id int, content string, commentType string) adoclient.Comment {
	now := adoclient.Time{Time: time.Now()}
	return adoclient.Comment{ID: id, Content: content, CommentType: commentType, PublishedDate: now, LastUpdatedDate: now}
}

// threadsTestProvider answers thread reads with threads and identity lookups with people.
func threadsTestProvider(t *testing.T, threads []adoclient.Thread, people ...adoclient.IdentityRef) *Provider {
	provider := newPullRequestTestProvider(&mockGitClient{})
	provider.client.ado = adoTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/threads"):
			writeJSON(t, w, valueList[adoclient.Thread]{Value: threads})
		case strings.HasSuffix(r.URL.Path, "/_apis/identities"):
			var found []map[string]string
			for _, person := range people {
				found = append(found, map[string]string{"id": person.ID, "providerDisplayName": person.DisplayName})
			}
			writeJSON(t, w, valueList[map[string]string]{Value: found})
		default:
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	return provider
}

func TestDescribeVote(t *testing.T) {
	tests := map[string]string{
		"Johan Forsgren voted 10":                    "Johan Forsgren approved",
		"Johan Forsgren voted 5":                     "Johan Forsgren approved with suggestions",
		"Johan Forsgren voted 0":                     "Johan Forsgren reset their vote",
		"Johan Forsgren voted -5":                    "Johan Forsgren is waiting for the author",
		"Johan Forsgren voted -10":                   "Johan Forsgren rejected",
		"Johan Forsgren voted 3":                     "Johan Forsgren voted 3",
		"The reference refs/heads/main was updated.": "The reference refs/heads/main was updated.",
	}
	for content, expected := range tests {
		if got := describeVote(content); got != expected {
			t.Errorf("describeVote(%q) = %q, want %q", content, got, expected)
		}
	}
}

func TestGetComments_CarriesTheThreadAndItsResolution(t *testing.T) {
	threads := []adoclient.Thread{
		{ID: 1, Status: adoclient.ThreadStatusActive, Comments: []adoclient.Comment{
			testThreadComment(1, "Question", adoclient.CommentTypeText),
			testThreadComment(2, "Reply", adoclient.CommentTypeText),
		}},
		{ID: 2, Status: adoclient.ThreadStatusFixed, Comments: []adoclient.Comment{testThreadComment(3, "Done", adoclient.CommentTypeText)}},
	}

	comments, err := threadsTestProvider(t, threads).GetComments(context.Background(), domain.PRIdentifier{Repository: testRepository, Number: 1})
	if err != nil {
		t.Fatal(err)
	}

	if comments[1].ThreadID != "1" || comments[1].ThreadState != domain.ThreadStateActive {
		t.Errorf("expected the reply in the active thread 1, got %+v", comments[1])
	}
	if summary := domain.SummarizeThreads(comments); summary.Resolved != 1 || summary.Total != 2 {
		t.Errorf("expected 1 of 2 threads resolved, got %+v", summary)
	}
}

func TestGetComments_TranslatesVotesAndNormalisesPositions(t *testing.T) {
	right, left := 12, 4
	path := "/src/app.go"
	threads := []adoclient.Thread{
		{Comments: []adoclient.Comment{testThreadComment(1, "Johan voted 10", adoclient.CommentTypeSystem)}},
		{
			ThreadContext: &adoclient.ThreadContext{FilePath: path, RightFileStart: &adoclient.Position{Line: right}},
			Comments:      []adoclient.Comment{testThreadComment(2, "Rename this", adoclient.CommentTypeText)},
		},
		{
			ThreadContext: &adoclient.ThreadContext{FilePath: path, LeftFileStart: &adoclient.Position{Line: left}},
			Comments:      []adoclient.Comment{testThreadComment(3, "Why delete?", adoclient.CommentTypeText)},
		},
	}

	comments, err := threadsTestProvider(t, threads).GetComments(context.Background(), domain.PRIdentifier{Repository: testRepository, Number: 1})
	if err != nil {
		t.Fatal(err)
	}

	if comments[0].Body != "Johan approved" || !comments[0].IsSystem {
		t.Errorf("expected the vote translated and marked as system, got %+v", comments[0])
	}
	if comments[1].FilePath != "src/app.go" || comments[1].Line != right || comments[1].Side != domain.CommentSideRight {
		t.Errorf("expected a right-side comment on src/app.go:12, got %+v", comments[1])
	}
	if comments[2].Line != left || comments[2].Side != domain.CommentSideLeft || comments[2].IsSystem {
		t.Errorf("expected a left-side comment on line 4, got %+v", comments[2])
	}
}

func TestGetComments_ShowsMentionsByName(t *testing.T) {
	threads := []adoclient.Thread{{Comments: []adoclient.Comment{
		testThreadComment(1, "@<11111111-aaaa> can you check, @<99999999-zzzz>?", adoclient.CommentTypeText),
	}}}
	people := adoclient.IdentityRef{ID: "11111111-aaaa", DisplayName: "Anna"}

	comments, err := threadsTestProvider(t, threads, people).GetComments(context.Background(), domain.PRIdentifier{Repository: testRepository, Number: 1})
	if err != nil {
		t.Fatal(err)
	}

	if comments[0].Body != "@Anna can you check, @<99999999-zzzz>?" {
		t.Errorf("expected the known mention shown by name, got %q", comments[0].Body)
	}
}

func TestGetComments_KeepsMentionsWhenIdentitiesCannotBeResolved(t *testing.T) {
	provider := newPullRequestTestProvider(&mockGitClient{})
	body := "@<11111111-aaaa> please look"
	provider.client.ado = adoTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/threads") {
			writeJSON(t, w, valueList[adoclient.Thread]{Value: []adoclient.Thread{{Comments: []adoclient.Comment{testThreadComment(1, body, adoclient.CommentTypeText)}}}})
			return
		}
		w.WriteHeader(http.StatusForbidden)
	})

	comments, err := provider.GetComments(context.Background(), domain.PRIdentifier{Repository: testRepository, Number: 1})
	if err != nil || comments[0].Body != body {
		t.Fatalf("comments = %+v, err = %v; want the mention kept", comments, err)
	}
}
