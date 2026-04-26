package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/ghpr"
	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

// Flag-name constants — used in multiple `MarkFlagsMutuallyExclusive` calls
// and in tests, so single-source them here.
const (
	flagBranch      = "branch"
	flagForceBranch = "force-branch"
	flagTrack       = "track"
	flagNoTrack     = "no-track"
	flagQuiet       = "--quiet" // git CLI form (for fetch/worktree-add args)
)

// addOpts groups the shared flag values consumed by both the passthrough and
// PR-driven paths. Keeping them in a struct avoids long parameter lists on
// the helper functions.
type addOpts struct {
	force       bool
	detach      bool
	noCheckout  bool
	lock        bool
	reason      string
	orphan      bool
	branch      string // -b
	forceBranch string // -B
	track       bool
	noTrack     bool
	guessRemote bool
	quiet       bool
	prNumber    int
}

func newAddCmd() *cobra.Command {
	var opts addOpts

	cmd := &cobra.Command{
		Use:     "add [flags] <path> [<commit-ish>]",
		Aliases: []string{"a", "new"},
		Short:   "Create a new worktree at <path>",
		Long: `Create a worktree at <path> and check out <commit-ish> into it.

If <commit-ish> is omitted and -b/-B aren't given, a branch named after
basename(<path>) is created (or checked out if it already exists).

With --pr <number> the worktree is created from a GitHub pull request: the
PR's head ref is fetched into a local branch and checked out at <path>. The
local branch defaults to the PR's head branch name; pass --branch to override.`,
		Example: `  # New branch off HEAD, worktree at ../hotfix
  gh wt add ../hotfix

  # Check out an existing branch in a new worktree
  gh wt add ../feature feature-branch

  # Throwaway worktree with detached HEAD
  gh wt add --detach ../scratch

  # Worktree from a GitHub pull request
  gh wt add --pr 123 ../review-pr-123`,
		Args: func(cmd *cobra.Command, args []string) error {
			// With --pr the worktree's commit-ish is the PR head, so only
			// <path> is allowed; without it we accept the standard
			// `<path> [<commit-ish>]` form.
			if opts.prNumber > 0 {
				return requireArgs(1, 1,
					"gh wt add --pr 123 ../review-pr-123",
					"gh wt add --pr 123 --branch pr-123 ../review-pr-123",
				)(cmd, args)
			}
			return requireArgs(1, 2,
				"gh wt add ../hotfix",
				"gh wt add ../feature feature-branch",
				"gh wt add --detach ../scratch",
			)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.prNumber > 0 {
				return runAddFromPR(args[0], &opts)
			}
			return runAddPassthrough(args, &opts)
		},
	}

	registerAddFlags(cmd, &opts)
	return cmd
}

func registerAddFlags(cmd *cobra.Command, opts *addOpts) {
	f := cmd.Flags()
	f.BoolVarP(&opts.force, "force", "f", false, "Override safety checks (e.g. branch already checked out elsewhere)")
	f.BoolVar(&opts.detach, "detach", false, "Detach HEAD in the new worktree")
	f.BoolVar(&opts.noCheckout, "no-checkout", false, "Suppress file checkout in the new worktree")
	f.BoolVar(&opts.lock, "lock", false, "Lock the new worktree immediately")
	f.StringVar(&opts.reason, "reason", "", "Reason string stored alongside --lock")
	f.BoolVar(&opts.orphan, "orphan", false, "Create the worktree on a new orphan branch")
	f.StringVarP(&opts.branch, flagBranch, "b", "", "Local branch name for the worktree (overrides default)")
	f.StringVarP(&opts.forceBranch, flagForceBranch, "B", "", "Like -b, but reset <name> if it already exists")
	f.BoolVar(&opts.track, flagTrack, false, "Set upstream when creating a branch from a remote ref")
	f.BoolVar(&opts.noTrack, flagNoTrack, false, "Do not set upstream, even if branch.autoSetupMerge is true")
	f.BoolVar(&opts.guessRemote, "guess-remote", false, "Guess remote-tracking branch when no commit-ish is given")
	f.BoolVarP(&opts.quiet, "quiet", "q", false, "Suppress feedback messages")
	f.IntVar(&opts.prNumber, "pr", 0, "Create the worktree from GitHub pull request <number>")

	cmd.MarkFlagsMutuallyExclusive(flagBranch, flagForceBranch)
	cmd.MarkFlagsMutuallyExclusive(flagTrack, flagNoTrack)
	// --pr drives the branch and commit-ish itself; combining it with these
	// other modes would produce contradictory git invocations.
	cmd.MarkFlagsMutuallyExclusive("pr", "detach")
	cmd.MarkFlagsMutuallyExclusive("pr", "orphan")
	cmd.MarkFlagsMutuallyExclusive("pr", flagForceBranch)
	cmd.MarkFlagsMutuallyExclusive("pr", flagTrack)
	cmd.MarkFlagsMutuallyExclusive("pr", flagNoTrack)
	cmd.MarkFlagsMutuallyExclusive("pr", "guess-remote")
}

// runAddPassthrough builds a `git worktree add` invocation that mirrors the
// user's flags exactly, then delegates to git.
func runAddPassthrough(args []string, opts *addOpts) error {
	gitArgs := make([]string, 0, 16)
	if opts.force {
		gitArgs = append(gitArgs, "--force")
	}
	if opts.detach {
		gitArgs = append(gitArgs, "--detach")
	}
	if opts.noCheckout {
		gitArgs = append(gitArgs, "--no-checkout")
	}
	if opts.lock {
		gitArgs = append(gitArgs, "--lock")
		if opts.reason != "" {
			gitArgs = append(gitArgs, "--reason", opts.reason)
		}
	}
	if opts.orphan {
		gitArgs = append(gitArgs, "--orphan")
	}
	if opts.branch != "" {
		gitArgs = append(gitArgs, "-b", opts.branch)
	}
	if opts.forceBranch != "" {
		gitArgs = append(gitArgs, "-B", opts.forceBranch)
	}
	if opts.track {
		gitArgs = append(gitArgs, "--track")
	}
	if opts.noTrack {
		gitArgs = append(gitArgs, "--no-track")
	}
	if opts.guessRemote {
		gitArgs = append(gitArgs, "--guess-remote")
	}
	if opts.quiet {
		gitArgs = append(gitArgs, flagQuiet)
	}
	gitArgs = append(gitArgs, args...)

	// TODO(gh-feature): support `--issue <number>` to create a branch
	// named after the issue (e.g. issue-123-short-title).
	return gitx.RunWorktree("add", gitArgs...)
}

// runAddFromPR fetches GitHub PR metadata, brings the PR's head ref into a
// local branch, and creates a worktree at path on that branch. We assume
// "origin" points at the base repo — the common single-remote setup. Smarter
// remote detection (forks, custom remote names) is a future enhancement.
func runAddFromPR(path string, opts *addOpts) error {
	pr, err := ghpr.Fetch(opts.prNumber)
	if err != nil {
		return err
	}

	localBranch := opts.branch
	if localBranch == "" {
		localBranch = pr.Head.Ref
	}

	if !opts.quiet {
		printPRSummary(pr, localBranch)
	}

	if err := fetchPRRef(opts.prNumber, localBranch, opts.quiet); err != nil {
		return err
	}

	wtArgs := make([]string, 0, 8)
	if opts.force {
		wtArgs = append(wtArgs, "--force")
	}
	if opts.noCheckout {
		wtArgs = append(wtArgs, "--no-checkout")
	}
	if opts.lock {
		wtArgs = append(wtArgs, "--lock")
		if opts.reason != "" {
			wtArgs = append(wtArgs, "--reason", opts.reason)
		}
	}
	if opts.quiet {
		wtArgs = append(wtArgs, flagQuiet)
	}
	wtArgs = append(wtArgs, path, localBranch)

	return gitx.RunWorktree("add", wtArgs...)
}

func printPRSummary(pr *ghpr.PullRequest, localBranch string) {
	fmt.Fprintf(os.Stderr, "PR #%d (%s): %s\n", pr.Number, pr.StateLabel(), pr.Title)
	if pr.IsFromFork() {
		fmt.Fprintf(os.Stderr, "  head: %s (fork) → %s\n", pr.Head.Repo.FullName, pr.Head.Ref)
	} else {
		fmt.Fprintf(os.Stderr, "  head: %s\n", pr.Head.Ref)
	}
	fmt.Fprintf(os.Stderr, "  fetching into local branch '%s'…\n", localBranch)
}

// fetchPRRef force-fetches refs/pull/<n>/head into a local branch. The leading
// "+" forces the update so users always get the latest PR tip even if they
// have a stale copy locally; this matches `gh pr checkout` behaviour and is a
// v1 trade-off — see README for the safety implications.
func fetchPRRef(prNum int, localBranch string, quiet bool) error {
	refspec := fmt.Sprintf("+refs/pull/%d/head:refs/heads/%s", prNum, localBranch)
	fetchArgs := []string{"fetch"}
	if quiet {
		fetchArgs = append(fetchArgs, flagQuiet)
	}
	fetchArgs = append(fetchArgs, "origin", refspec)
	return gitx.Run(fetchArgs...)
}
