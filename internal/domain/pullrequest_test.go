package domain

import "testing"

func TestIsOwnOpen_OnlyForTheUsersOpenPullRequests(t *testing.T) {
	cases := []struct {
		name string
		pr   PullRequest
		want bool
	}{
		{"own open", PullRequest{Category: PRCategoryAuthored, Status: PRStatusOpen}, true},
		{"own merged", PullRequest{Category: PRCategoryAuthored, Status: PRStatusMerged}, false},
		{"own abandoned", PullRequest{Category: PRCategoryAuthored, Status: PRStatusClosed}, false},
		{"assigned open", PullRequest{Category: PRCategoryAssigned, Status: PRStatusOpen}, false},
		{"other open", PullRequest{Category: PRCategoryOther, Status: PRStatusOpen}, false},
	}
	for _, tc := range cases {
		if got := tc.pr.IsOwnOpen(); got != tc.want {
			t.Errorf("%s: IsOwnOpen() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
