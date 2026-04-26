package cmd

import (
	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

func newMoveCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:     "move [-f] <worktree> <new-path>",
		Aliases: []string{"mv"},
		Short:   "Move a worktree to a new location",
		Long: `Move <worktree> to <new-path>. The worktree must not be locked or have
uncommitted changes; pass --force to override these checks.`,
		Example: `  gh wt move ../old-spot ../new-spot
  gh wt move -f ../dirty-wt ../moved`,
		Args: requireArgs(2, 2,
			"gh wt move ../old-spot ../new-spot",
			"gh wt move -f ../dirty-wt ../moved",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			gitArgs := make([]string, 0, 3)
			if force {
				gitArgs = append(gitArgs, "--force")
			}
			gitArgs = append(gitArgs, args...)
			return gitx.RunWorktree("move", gitArgs...)
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Move even when the worktree is dirty or locked")

	return cmd
}
