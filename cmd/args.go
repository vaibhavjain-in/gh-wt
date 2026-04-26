package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// requireArgs returns a cobra positional-arg validator that produces a
// friendly multi-line error including the command's usage and examples
// when the argument count falls outside [min, max]. Use max=-1 for
// unbounded. Examples should be written as the user would type them
// (i.e. starting with "gh wt …").
func requireArgs(min, max int, examples ...string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		n := len(args)
		if n >= min && (max < 0 || n <= max) {
			return nil
		}
		return formatArgsError(cmd, min, max, n, examples)
	}
}

// formatArgsError renders the user-facing error. We prepend "gh " ourselves
// because cobra's CommandPath/UseLine use the root command's name ("wt"),
// but users invoke this binary as a gh extension.
func formatArgsError(cmd *cobra.Command, min, max, got int, examples []string) error {
	fullCmd := "gh " + cmd.CommandPath()
	useLine := "gh " + cmd.UseLine()

	var b strings.Builder
	if min == 0 && max == 0 {
		fmt.Fprintf(&b, "%s does not accept any arguments; got %d.\n\nUsage:\n  %s",
			fullCmd, got, useLine)
	} else {
		fmt.Fprintf(&b, "%s requires %s, got %d.\n\nUsage:\n  %s",
			fullCmd, describeArgRange(min, max), got, useLine)
	}

	if len(examples) > 0 {
		b.WriteString("\n\nExample")
		if len(examples) > 1 {
			b.WriteString("s")
		}
		b.WriteString(":")
		for _, ex := range examples {
			fmt.Fprintf(&b, "\n  %s", ex)
		}
	}

	fmt.Fprintf(&b, "\n\nRun '%s --help' for full options.", fullCmd)
	return fmt.Errorf("%s", b.String())
}

func describeArgRange(min, max int) string {
	noun := func(n int) string {
		if n == 1 {
			return "argument"
		}
		return "arguments"
	}
	switch {
	case min == max:
		return fmt.Sprintf("exactly %d %s", min, noun(min))
	case max < 0:
		return fmt.Sprintf("at least %d %s", min, noun(min))
	default:
		return fmt.Sprintf("between %d and %d %s", min, max, noun(max))
	}
}
