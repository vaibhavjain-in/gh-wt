// Package ghpr fetches GitHub pull request metadata for the current repo.
//
// It is intentionally narrow: just enough to power features like
// `gh wt add --pr <n>` (worktree from PR head) and, later, PR annotations on
// `gh wt list` and merged-PR detection for `gh wt clean`.
package ghpr

import (
	"errors"
	"fmt"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
)

// PullRequest captures the subset of fields we care about. We unmarshal
// directly into this struct via the JSON tags.
type PullRequest struct {
	Number  int    `json:"number"`
	State   string `json:"state"` // "open" or "closed"
	Merged  bool   `json:"merged"`
	Title   string `json:"title"`
	HTMLURL string `json:"html_url"`

	Head struct {
		Ref  string `json:"ref"` // branch name on the head repo
		SHA  string `json:"sha"`
		Repo struct {
			Name     string `json:"name"`
			FullName string `json:"full_name"` // "owner/repo"
			Fork     bool   `json:"fork"`
		} `json:"repo"`
	} `json:"head"`

	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

// IsFromFork reports whether the PR's head ref lives in a different repo
// than its base — i.e. it was opened from a fork.
func (p *PullRequest) IsFromFork() bool {
	return p.Head.Repo.Fork
}

// StateLabel renders a short human label like "open", "merged", or "closed".
func (p *PullRequest) StateLabel() string {
	if p.Merged {
		return "merged"
	}
	return p.State
}

// Fetch returns metadata for PR #number in the current GitHub repository.
// The current repo is resolved the same way `gh` resolves it (git remote
// lookup), so calls from inside any clone or worktree just work.
func Fetch(number int) (*PullRequest, error) {
	if number <= 0 {
		return nil, fmt.Errorf("invalid PR number: %d", number)
	}

	repo, err := repository.Current()
	if err != nil {
		return nil, fmt.Errorf("could not determine current GitHub repository: %w", err)
	}

	client, err := api.DefaultRESTClient()
	if err != nil {
		return nil, fmt.Errorf("could not create GitHub API client: %w", err)
	}

	path := fmt.Sprintf("repos/%s/%s/pulls/%d", repo.Owner, repo.Name, number)

	var pr PullRequest
	if err := client.Get(path, &pr); err != nil {
		var httpErr *api.HTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode == 404 {
			return nil, fmt.Errorf("PR #%d not found in %s/%s", number, repo.Owner, repo.Name)
		}
		return nil, fmt.Errorf("fetching PR #%d: %w", number, err)
	}
	return &pr, nil
}
