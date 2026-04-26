package cmd

import (
	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

func newRepairCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "repair [<path>...]",
		Aliases: []string{"fix"},
		Short:   "Repair worktree administrative files",
		Long: `Repair the back-pointers between the main repository and its linked
worktrees after either side has been moved on disk.

Run with no arguments from inside the main repo to repair all known
worktrees, or pass explicit paths to repair specific ones.`,
		Example: `  # From the main repo, fix every linked worktree
  gh wt repair

  # Fix specific worktrees
  gh wt repair ../feature-a ../feature-b`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return gitx.RunWorktree("repair", args...)
		},
	}

	return cmd
}
