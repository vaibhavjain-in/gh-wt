// Package gitx is a thin wrapper around shelling out to the local `git` binary.
//
// gh-wt subcommands ultimately delegate to `git worktree <sub> ...` (and, for
// the GitHub-aware paths, to plain `git fetch` and friends). Centralising the
// exec here lets us standardise stdio wiring and surface consistent errors.
package gitx

import (
	"fmt"
	"os/exec"
	"strings"

	"os"
)

// Error indicates that `git` ran but exited with a non-zero status. The exit
// code is preserved so the top-level entry point can mirror it via os.Exit,
// keeping passthrough scripts behaving the same as if they invoked git directly.
type Error struct {
	ExitCode int
	Args     []string
}

func (e *Error) Error() string {
	return fmt.Sprintf("git %s: exit %d", strings.Join(e.Args, " "), e.ExitCode)
}

// Run executes `git <args...>` with stdio wired to the caller's terminal.
// Returns *Error on non-zero exit, or a wrapped error if git couldn't be
// launched at all.
func Run(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return &Error{ExitCode: exitErr.ExitCode(), Args: args}
		}
		return fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

// RunWorktree is a convenience wrapper for `git worktree <sub> <args...>`.
func RunWorktree(sub string, args ...string) error {
	full := append([]string{"worktree", sub}, args...)
	return Run(full...)
}
