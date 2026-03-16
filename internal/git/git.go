package git

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Runner executes shell commands.
type Runner interface {
	Run(name string, args ...string) (string, error)
}

// ExecRunner runs real commands via os/exec.
type ExecRunner struct{}

func (r *ExecRunner) Run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// Git wraps common git operations.
type Git struct {
	runner Runner
}

// New creates a Git instance that runs real git commands.
func New() *Git {
	return &Git{runner: &ExecRunner{}}
}

// NewWithRunner creates a Git instance with a custom runner (for testing).
func NewWithRunner(r Runner) *Git {
	return &Git{runner: r}
}

// Commit stages all changes and commits with the given message.
func (g *Git) Commit(msg string) error {
	out, err := g.runner.Run("git", "add", "-A")
	if err != nil {
		return fmt.Errorf("staging changes: %s\n%s", err, out)
	}

	// Check if there's anything to commit
	_, err = g.runner.Run("git", "diff", "--cached", "--quiet")
	if err == nil {
		return fmt.Errorf("nothing to commit")
	}

	out, err = g.runner.Run("git", "commit", "-m", msg)
	if err != nil {
		return fmt.Errorf("committing: %s\n%s", err, out)
	}

	fmt.Println(out)
	return nil
}

// Push pushes the current branch to origin.
func (g *Git) Push() error {
	branch, err := g.currentBranch()
	if err != nil {
		return err
	}

	out, err := g.runner.Run("git", "push", "origin", branch)
	if err != nil {
		return fmt.Errorf("pushing: %s\n%s", err, out)
	}

	fmt.Printf("pushed to origin/%s\n", branch)
	return nil
}

// Pull pulls the current branch from origin.
func (g *Git) Pull() error {
	branch, err := g.currentBranch()
	if err != nil {
		return err
	}

	out, err := g.runner.Run("git", "pull", "origin", branch)
	if err != nil {
		return fmt.Errorf("pulling: %s\n%s", err, out)
	}

	fmt.Println(out)
	return nil
}

// Sync pulls then pushes the current branch.
func (g *Git) Sync() error {
	if err := g.Pull(); err != nil {
		return err
	}
	return g.Push()
}

// Status shows the short status of the repo.
func (g *Git) Status() error {
	out, err := g.runner.Run("git", "status", "--short")
	if err != nil {
		return fmt.Errorf("getting status: %s\n%s", err, out)
	}

	if out == "" {
		fmt.Println("clean")
	} else {
		fmt.Println(out)
	}
	return nil
}

// PR pushes the current branch and opens a pull request with the given title.
func (g *Git) PR(title string) error {
	branch, err := g.currentBranch()
	if err != nil {
		return err
	}

	if branch == "main" || branch == "master" {
		return fmt.Errorf("can't open a PR from %s", branch)
	}

	out, err := g.runner.Run("git", "push", "-u", "origin", branch)
	if err != nil {
		return fmt.Errorf("pushing: %s\n%s", err, out)
	}

	out, err = g.runner.Run("gh", "pr", "create", "--title", title, "--fill")
	if err != nil {
		return fmt.Errorf("creating pr: %s\n%s", err, out)
	}

	fmt.Println(out)
	return nil
}

// Undo resets the last commit but keeps the changes staged.
func (g *Git) Undo() error {
	out, err := g.runner.Run("git", "reset", "--soft", "HEAD~1")
	if err != nil {
		return fmt.Errorf("undoing commit: %s\n%s", err, out)
	}

	fmt.Println("undid last commit, changes are staged")
	return nil
}

// Start creates a new branch from up-to-date main (or master).
func (g *Git) Start(name string) error {
	// Figure out if the default branch is main or master
	defaultBranch := "main"
	_, err := g.runner.Run("git", "rev-parse", "--verify", "refs/heads/main")
	if err != nil {
		_, err2 := g.runner.Run("git", "rev-parse", "--verify", "refs/heads/master")
		if err2 != nil {
			return fmt.Errorf("could not find main or master branch")
		}
		defaultBranch = "master"
	}

	out, err := g.runner.Run("git", "fetch", "origin", defaultBranch)
	if err != nil {
		return fmt.Errorf("fetching: %s\n%s", err, out)
	}

	out, err = g.runner.Run("git", "checkout", "-b", name, "origin/"+defaultBranch)
	if err != nil {
		return fmt.Errorf("creating branch: %s\n%s", err, out)
	}

	fmt.Printf("started branch %s from %s\n", name, defaultBranch)
	return nil
}

func (g *Git) currentBranch() (string, error) {
	out, err := g.runner.Run("git", "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", fmt.Errorf("getting current branch: %s\n%s", err, out)
	}
	return out, nil
}
