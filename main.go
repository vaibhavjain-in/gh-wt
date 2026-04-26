// gh-wt is a GitHub CLI extension that wraps `git worktree` with GitHub-aware
// conveniences. The entry point is intentionally tiny; the command tree lives
// in the cmd/ package so it can be tested in isolation.
package main

import (
	"os"

	"github.com/vaibhavjain-in/gh-wt/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
