package azuredevops

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

func extractBranchName(refName string) string {
	return strings.TrimPrefix(refName, "refs/heads/")
}

func parseRepositoryIdentifier(repository string) (project, repo string, err error) {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: expected 'project/repo', got '%s'", repository)
	}
	return parts[0], parts[1], nil
}

func buildRepositoryIdentifier(projectName, repoName string) string {
	return fmt.Sprintf("%s/%s", projectName, repoName)
}

func mergeConflictStatus(mergeStatus string) domain.MergeConflictStatus {
	switch mergeStatus {
	case adoclient.MergeStatusSucceeded:
		return domain.MergeConflictNone
	case adoclient.MergeStatusConflicts:
		return domain.MergeConflictFound
	case adoclient.MergeStatusQueued:
		return domain.MergeConflictChecking
	default:
		return domain.MergeConflictUnknown
	}
}

var fileSides = map[string]adoclient.FileSide{
	domain.CommentSideRight: adoclient.FileSideRight,
	domain.CommentSideLeft:  adoclient.FileSideLeft,
}

// fileSide maps a comment side to the file version Azure DevOps counts the line in; no side is
// the new file, where most comments go.
func fileSide(side string) adoclient.FileSide {
	if fileSide, ok := fileSides[side]; ok {
		return fileSide
	}
	return adoclient.FileSideRight
}

func commentSide(side adoclient.FileSide) string {
	for commentSide, fileSide := range fileSides {
		if fileSide == side {
			return commentSide
		}
	}
	return ""
}

var voteMessage = regexp.MustCompile(`^(.+) voted (-?\d+)$`)

var voteDescriptions = map[string]string{
	"10":  "approved",
	"5":   "approved with suggestions",
	"0":   "reset their vote",
	"-5":  "is waiting for the author",
	"-10": "rejected",
}

// describeVote turns Azure DevOps' "<name> voted 10" system comments into "<name> approved".
func describeVote(content string) string {
	voter, description, isVote := parseVote(content)
	if !isVote {
		return content
	}
	return voter + " " + description
}

// parseVote splits a "<name> voted 10" system comment into the voter and "approved"; isVote is
// false for other system comments and unknown votes.
func parseVote(content string) (voter, description string, isVote bool) {
	match := voteMessage.FindStringSubmatch(content)
	if match == nil {
		return "", "", false
	}
	description, known := voteDescriptions[match[2]]
	return match[1], description, known
}

func threadStateOf(thread adoclient.Thread) domain.ThreadState {
	if thread.IsResolved() {
		return domain.ThreadStateResolved
	}
	return domain.ThreadStateActive
}
