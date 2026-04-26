package cmd

import (
	"github.com/spf13/cobra"

	"github.com/vaibhavjain-in/gh-wt/internal/gitx"
)

func newListCmd() *cobra.Command {
	var (
		verbose   bool
		porcelain bool
		nullSep   bool
		expire    string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List details of each working tree",
		Long: `List each worktree along with its path, the commit checked out, the
branch (if any), and lock status.

Use --porcelain for a stable, machine-readable output suitable for scripting.`,
		Example: `  gh wt list
  gh wt list --porcelain
  gh wt list -v --expire 90.days.ago`,
		Args: requireArgs(0, 0,
			"gh wt list",
			"gh wt list --porcelain",
			"gh wt list -v --expire 90.days.ago",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			gitArgs := make([]string, 0, 4)
			if verbose {
				gitArgs = append(gitArgs, "--verbose")
			}
			if porcelain {
				gitArgs = append(gitArgs, "--porcelain")
			}
			if nullSep {
				gitArgs = append(gitArgs, "-z")
			}
			if expire != "" {
				gitArgs = append(gitArgs, "--expire", expire)
			}

			// TODO(gh-feature): when not in --porcelain mode, annotate each
			// linked worktree with its PR number, PR state (open/merged/closed),
			// and latest CI status using the GitHub API via go-gh.
			return gitx.RunWorktree("list", gitArgs...)
		},
	}

	f := cmd.Flags()
	f.BoolVarP(&verbose, "verbose", "v", false, "Show extra information about each worktree")
	f.BoolVar(&porcelain, "porcelain", false, "Output in an easy-to-parse format for scripts")
	f.BoolVarP(&nullSep, "null", "z", false, "Terminate records with NUL (use with --porcelain)")
	f.StringVar(&expire, "expire", "", "With --verbose, annotate worktrees considered prunable")

	cmd.MarkFlagsMutuallyExclusive("verbose", "porcelain")

	return cmd
}
