package cmd

import (
	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

func newPruneCmd() *cobra.Command {
	var (
		dryRun  bool
		verbose bool
		expire  string
	)

	cmd := &cobra.Command{
		Use:     "prune",
		Aliases: []string{"gc"},
		Short:   "Remove administrative files for stale worktrees",
		Long: `Remove the admin files in $GIT_DIR/worktrees for any worktrees whose
working directory no longer exists. Use --dry-run to preview.`,
		Example: `  gh wt prune --dry-run -v
  gh wt prune --expire 30.days.ago`,
		Args: requireArgs(0, 0,
			"gh wt prune --dry-run -v",
			"gh wt prune --expire 30.days.ago",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			gitArgs := make([]string, 0, 4)
			if dryRun {
				gitArgs = append(gitArgs, "--dry-run")
			}
			if verbose {
				gitArgs = append(gitArgs, "--verbose")
			}
			if expire != "" {
				gitArgs = append(gitArgs, "--expire", expire)
			}
			return gitx.RunWorktree("prune", gitArgs...)
		},
	}

	f := cmd.Flags()
	f.BoolVarP(&dryRun, "dry-run", "n", false, "Show what would be pruned without removing anything")
	f.BoolVarP(&verbose, "verbose", "v", false, "Report each removed entry")
	f.StringVar(&expire, "expire", "", "Only prune entries older than the given time (e.g. 30.days.ago)")

	return cmd
}
