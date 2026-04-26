package cmd

import (
	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

func newUnlockCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "unlock <worktree>",
		Aliases: []string{"ul", "unlk"},
		Short:   "Unlock a previously locked worktree",
		Long:    `Unlock <worktree>, allowing it to be pruned, moved, or removed again.`,
		Example: `  gh wt unlock ../release-1.x`,
		Args: requireArgs(1, 1,
			"gh wt unlock ../release-1.x",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			return gitx.RunWorktree("unlock", args...)
		},
	}

	return cmd
}
