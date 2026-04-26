// Package cmd defines the cobra command tree for the `gh wt` extension.
package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

// version is set at build time via -ldflags "-X github.com/vaibhavjain-in/gh-wt/cmd.version=..."
var version = "dev"

// NewRootCmd returns the root `gh wt` command with all subcommands attached.
// It is exposed as a constructor (rather than a package-level var) so tests
// can build a fresh tree per invocation.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "wt",
		Short: "Manage git worktrees from the GitHub CLI",
		Long: `gh wt is a GitHub CLI extension that wraps "git worktree" with
GitHub-aware conveniences (PR-based worktrees, PR/CI annotations on listings,
safety checks before removal, and bulk cleanup of merged-PR worktrees).

Each subcommand mirrors its "git worktree" counterpart so existing muscle
memory carries over.`,
		Version: version,
		// We handle error printing ourselves in Execute(): a *gitx.Error means
		// git already printed a diagnostic and we just need to mirror its exit
		// code, while other errors get a single clean "Error: …" line.
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(
		newAddCmd(),
		newListCmd(),
		newLockCmd(),
		newMoveCmd(),
		newPruneCmd(),
		newRemoveCmd(),
		newRepairCmd(),
		newUnlockCmd(),
	)

	return root
}

// Execute builds the root command and runs it. If the underlying error is a
// gitx.Error, the exit code is propagated via os.Exit so passthrough scripts
// see the same exit status they'd get from invoking git directly. All other
// errors are printed to stderr and returned to main, which exits 1.
func Execute() error {
	err := NewRootCmd().Execute()
	if err == nil {
		return nil
	}
	var gerr *gitx.Error
	if errors.As(err, &gerr) {
		// git already wrote its own diagnostic; just mirror the exit code.
		os.Exit(gerr.ExitCode)
	}
	fmt.Fprintln(os.Stderr, "Error:", err)
	return err
}
