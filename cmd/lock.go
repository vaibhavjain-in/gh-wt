package cmd

import (
	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

func newLockCmd() *cobra.Command {
	var reason string

	cmd := &cobra.Command{
		Use:     "lock [--reason <string>] <worktree>",
		Aliases: []string{"lk"},
		Short:   "Prevent a worktree from being pruned, moved, or removed",
		Long: `Lock the named worktree so it can't be pruned, moved, or removed.
Useful when the worktree lives on removable media or a network share that
is sometimes unmounted.`,
		Example: `  gh wt lock ../release-1.x
  gh wt lock --reason "on external SSD" ../release-1.x`,
		Args: requireArgs(1, 1,
			"gh wt lock ../release-1.x",
			`gh wt lock --reason "on external SSD" ../release-1.x`,
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			gitArgs := make([]string, 0, 4)
			if reason != "" {
				gitArgs = append(gitArgs, "--reason", reason)
			}
			gitArgs = append(gitArgs, args...)
			return gitx.RunWorktree("lock", gitArgs...)
		},
	}

	cmd.Flags().StringVar(&reason, "reason", "", "Human-readable reason for the lock")

	return cmd
}
