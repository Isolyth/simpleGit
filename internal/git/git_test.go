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
