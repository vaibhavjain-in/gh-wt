package cmd

import (
	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

func newRemoveCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "remove [-f] <worktree>",
		Short: "Remove a worktree",
		Long: `Remove the working tree at <worktree>. The worktree must be clean (no
modifications and no untracked files) and unlocked; pass --force to override.`,
		Example: `  gh wt remove ../old-feature
  gh wt remove -f ../dirty-wt`,
		Aliases: []string{"rm"},
		Args: requireArgs(1, 1,
			"gh wt remove ../old-feature",
			"gh wt rm -f ../dirty-wt",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			gitArgs := make([]string, 0, 2)
			if force {
				gitArgs = append(gitArgs, "--force")
			}
			gitArgs = append(gitArgs, args...)

			// TODO(gh-feature): before removing, query GitHub for the
			// worktree's branch and warn (with confirm prompt) if there is an
			// open PR or unpushed commits ahead of the remote.
			return gitx.RunWorktree("remove", gitArgs...)
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Remove even when the worktree is dirty or locked")

	return cmd
}
