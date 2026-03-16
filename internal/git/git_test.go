package git

import (
	"fmt"
	"strings"
	"testing"
)

type mockResult struct {
	output string
	err    error
}

type mockRunner struct {
	calls   [][]string
	results []mockResult
	idx     int
}

func newMock(results ...mockResult) *mockRunner {
	return &mockRunner{results: results}
}

func (m *mockRunner) Run(name string, args ...string) (string, error) {
	call := append([]string{name}, args...)
	m.calls = append(m.calls, call)

	if m.idx >= len(m.results) {
		return "", nil
	}

	r := m.results[m.idx]
	m.idx++
	return r.output, r.err
}

func (m *mockRunner) callAt(i int) string {
	if i >= len(m.calls) {
		return ""
	}
	return strings.Join(m.calls[i], " ")
}

// --- Commit tests ---

func TestCommitStagesAndCommits(t *testing.T) {
	mock := newMock(
		mockResult{"", nil},                          // git add -A
		mockResult{"", fmt.Errorf("exit status 1")},  // git diff --cached --quiet (changes exist)
		mockResult{"[main abc123] fix stuff", nil},    // git commit -m
	)
	g := NewWithRunner(mock)

	err := g.Commit("fix stuff")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := mock.callAt(0); got != "git add -A" {
		t.Errorf("call 0 = %q, want %q", got, "git add -A")
	}
	if got := mock.callAt(1); got != "git diff --cached --quiet" {
		t.Errorf("call 1 = %q, want %q", got, "git diff --cached --quiet")
	}
	if got := mock.callAt(2); got != "git commit -m fix stuff" {
		t.Errorf("call 2 = %q, want %q", got, "git commit -m fix stuff")
	}
}

func TestCommitNothingToCommit(t *testing.T) {
	mock := newMock(
		mockResult{"", nil}, // git add -A
		mockResult{"", nil}, // git diff --cached --quiet (no changes)
	)
	g := NewWithRunner(mock)

	err := g.Commit("whatever")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "nothing to commit") {
		t.Errorf("error = %q, want it to contain 'nothing to commit'", err)
	}
}

func TestCommitStagingFails(t *testing.T) {
	mock := newMock(
		mockResult{"fatal: not a git repo", fmt.Errorf("exit status 128")},
	)
	g := NewWithRunner(mock)

	err := g.Commit("msg")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "staging changes") {
		t.Errorf("error = %q, want it to contain 'staging changes'", err)
	}
}

func TestCommitFails(t *testing.T) {
	mock := newMock(
		mockResult{"", nil},                          // git add -A
		mockResult{"", fmt.Errorf("exit status 1")},  // git diff --cached --quiet
		mockResult{"error", fmt.Errorf("exit status 1")}, // git commit fails
	)
	g := NewWithRunner(mock)

	err := g.Commit("msg")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "committing") {
		t.Errorf("error = %q, want it to contain 'committing'", err)
	}
}

// --- Push tests ---

func TestPush(t *testing.T) {
	mock := newMock(
		mockResult{"main", nil}, // git rev-parse --abbrev-ref HEAD
		mockResult{"", nil},     // git push origin main
	)
	g := NewWithRunner(mock)

	err := g.Push()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := mock.callAt(1); got != "git push origin main" {
		t.Errorf("call 1 = %q, want %q", got, "git push origin main")
	}
}

func TestPushFails(t *testing.T) {
	mock := newMock(
		mockResult{"main", nil},
		mockResult{"rejected", fmt.Errorf("exit status 1")},
	)
	g := NewWithRunner(mock)

	err := g.Push()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "pushing") {
		t.Errorf("error = %q, want it to contain 'pushing'", err)
	}
}

// --- Pull tests ---

func TestPull(t *testing.T) {
	mock := newMock(
		mockResult{"dev", nil},               // git rev-parse --abbrev-ref HEAD
		mockResult{"Already up to date.", nil}, // git pull origin dev
	)
	g := NewWithRunner(mock)

	err := g.Pull()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := mock.callAt(1); got != "git pull origin dev" {
		t.Errorf("call 1 = %q, want %q", got, "git pull origin dev")
	}
}

func TestPullFails(t *testing.T) {
	mock := newMock(
		mockResult{"main", nil},
		mockResult{"conflict", fmt.Errorf("exit status 1")},
	)
	g := NewWithRunner(mock)

	err := g.Pull()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "pulling") {
		t.Errorf("error = %q, want it to contain 'pulling'", err)
	}
}

// --- Sync tests ---

func TestSync(t *testing.T) {
	mock := newMock(
		mockResult{"main", nil},               // pull: rev-parse
		mockResult{"Already up to date.", nil}, // pull: git pull
		mockResult{"main", nil},               // push: rev-parse
		mockResult{"", nil},                   // push: git push
	)
	g := NewWithRunner(mock)

	err := g.Sync()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.calls) != 4 {
		t.Errorf("expected 4 calls, got %d", len(mock.calls))
	}
}

func TestSyncFailsOnPull(t *testing.T) {
	mock := newMock(
		mockResult{"main", nil},
		mockResult{"conflict", fmt.Errorf("exit status 1")},
	)
	g := NewWithRunner(mock)

	err := g.Sync()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// Should fail on pull, never reach push
	if len(mock.calls) != 2 {
		t.Errorf("expected 2 calls (stopped at pull), got %d", len(mock.calls))
	}
}

// --- Status tests ---

func TestStatusClean(t *testing.T) {
	mock := newMock(
		mockResult{"", nil},
	)
	g := NewWithRunner(mock)

	err := g.Status()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := mock.callAt(0); got != "git status --short" {
		t.Errorf("call 0 = %q, want %q", got, "git status --short")
	}
}

func TestStatusWithChanges(t *testing.T) {
	mock := newMock(
		mockResult{" M file.go\n?? new.go", nil},
	)
	g := NewWithRunner(mock)

	err := g.Status()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestStatusFails(t *testing.T) {
	mock := newMock(
		mockResult{"fatal: not a repo", fmt.Errorf("exit status 128")},
	)
	g := NewWithRunner(mock)

	err := g.Status()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "getting status") {
		t.Errorf("error = %q, want it to contain 'getting status'", err)
	}
}

// --- PR tests ---

func TestPR(t *testing.T) {
	mock := newMock(
		mockResult{"feature-x", nil},                          // rev-parse (current branch)
		mockResult{"", nil},                                   // git push -u origin feature-x
		mockResult{"https://github.com/user/repo/pull/1", nil}, // gh pr create
	)
	g := NewWithRunner(mock)

	err := g.PR("add feature x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := mock.callAt(1); got != "git push -u origin feature-x" {
		t.Errorf("call 1 = %q, want %q", got, "git push -u origin feature-x")
	}
	if got := mock.callAt(2); got != "gh pr create --title add feature x --fill" {
		t.Errorf("call 2 = %q, want %q", got, "gh pr create --title add feature x --fill")
	}
}

func TestPRFromMainFails(t *testing.T) {
	mock := newMock(
		mockResult{"main", nil},
	)
	g := NewWithRunner(mock)

	err := g.PR("bad idea")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "can't open a PR from main") {
		t.Errorf("error = %q, want it to contain \"can't open a PR from main\"", err)
	}
}

func TestPRFromMasterFails(t *testing.T) {
	mock := newMock(
		mockResult{"master", nil},
	)
	g := NewWithRunner(mock)

	err := g.PR("bad idea")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "can't open a PR from master") {
		t.Errorf("error = %q, want it to contain \"can't open a PR from master\"", err)
	}
}

func TestPRPushFails(t *testing.T) {
	mock := newMock(
		mockResult{"feature-x", nil},
		mockResult{"rejected", fmt.Errorf("exit status 1")},
	)
	g := NewWithRunner(mock)

	err := g.PR("title")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "pushing") {
		t.Errorf("error = %q, want it to contain 'pushing'", err)
	}
}

// --- Undo tests ---

func TestUndo(t *testing.T) {
	mock := newMock(
		mockResult{"", nil}, // git reset --soft HEAD~1
	)
	g := NewWithRunner(mock)

	err := g.Undo()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := mock.callAt(0); got != "git reset --soft HEAD~1" {
		t.Errorf("call 0 = %q, want %q", got, "git reset --soft HEAD~1")
	}
}

func TestUndoFails(t *testing.T) {
	mock := newMock(
		mockResult{"fatal: no commits", fmt.Errorf("exit status 1")},
	)
	g := NewWithRunner(mock)

	err := g.Undo()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "undoing commit") {
		t.Errorf("error = %q, want it to contain 'undoing commit'", err)
	}
}

// --- Start tests ---

func TestStart(t *testing.T) {
	mock := newMock(
		mockResult{"", nil},  // rev-parse --verify refs/heads/main (exists)
		mockResult{"", nil},  // git fetch origin main
		mockResult{"", nil},  // git checkout -b feature origin/main
	)
	g := NewWithRunner(mock)

	err := g.Start("feature")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := mock.callAt(1); got != "git fetch origin main" {
		t.Errorf("call 1 = %q, want %q", got, "git fetch origin main")
	}
	if got := mock.callAt(2); got != "git checkout -b feature origin/main" {
		t.Errorf("call 2 = %q, want %q", got, "git checkout -b feature origin/main")
	}
}

func TestStartFallsBackToMaster(t *testing.T) {
	mock := newMock(
		mockResult{"", fmt.Errorf("exit status 1")}, // rev-parse main fails
		mockResult{"", nil},                          // rev-parse master succeeds
		mockResult{"", nil},                          // git fetch origin master
		mockResult{"", nil},                          // git checkout -b feature origin/master
	)
	g := NewWithRunner(mock)

	err := g.Start("feature")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := mock.callAt(2); got != "git fetch origin master" {
		t.Errorf("call 2 = %q, want %q", got, "git fetch origin master")
	}
	if got := mock.callAt(3); got != "git checkout -b feature origin/master" {
		t.Errorf("call 3 = %q, want %q", got, "git checkout -b feature origin/master")
	}
}

func TestStartNoDefaultBranch(t *testing.T) {
	mock := newMock(
		mockResult{"", fmt.Errorf("exit status 1")}, // main not found
		mockResult{"", fmt.Errorf("exit status 1")}, // master not found
	)
	g := NewWithRunner(mock)

	err := g.Start("feature")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "could not find main or master") {
		t.Errorf("error = %q, want it to contain 'could not find main or master'", err)
	}
}

func TestStartFetchFails(t *testing.T) {
	mock := newMock(
		mockResult{"", nil},                                     // main exists
		mockResult{"fatal: no remote", fmt.Errorf("exit status 1")}, // fetch fails
	)
	g := NewWithRunner(mock)

	err := g.Start("feature")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "fetching") {
		t.Errorf("error = %q, want it to contain 'fetching'", err)
	}
}

// --- currentBranch tests ---

func TestCurrentBranchFails(t *testing.T) {
	mock := newMock(
		mockResult{"", fmt.Errorf("exit status 128")},
	)
	g := NewWithRunner(mock)

	err := g.Push()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "getting current branch") {
		t.Errorf("error = %q, want it to contain 'getting current branch'", err)
	}
}
