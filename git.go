package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var ErrNotAGitRepo = errors.New("not a git repository (run from inside a repo)")
var ErrNoStagedChanges = errors.New("no staged changes — use `git add` first, or pass --all to auto-stage")

func IsGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	return cmd.Run() == nil
}

func GitDiff(staged bool) (string, error) {
	args := []string{"diff", "--no-color", "-U3"}
	if staged {
		args = append(args, "--staged")
	}
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "", fmt.Errorf("git diff: %w", err)
	}
	return string(out), nil
}

func StageAll() error {
	cmd := exec.Command("git", "add", "-A")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git add -A: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

func RecentCommits(n int) ([]string, error) {
	if n <= 0 {
		n = 10
	}
	out, err := exec.Command("git", "log", fmt.Sprintf("-n%d", n), "--pretty=format:%s").Output()
	if err != nil {
		return nil, nil
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var msgs []string
	for _, l := range lines {
		if l = strings.TrimSpace(l); l != "" {
			msgs = append(msgs, l)
		}
	}
	return msgs, nil
}

func Commit(message string, amend bool) error {
	args := []string{"commit", "-m", message}
	if amend {
		args = []string{"commit", "--amend", "-m", message}
	}
	cmd := exec.Command("git", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git commit: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

func ChangedFiles(staged bool) ([]string, error) {
	args := []string{"diff", "--name-only"}
	if staged {
		args = append(args, "--staged")
	}
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, err
	}
	files := strings.Split(strings.TrimSpace(string(out)), "\n")
	var clean []string
	for _, f := range files {
		if f = strings.TrimSpace(f); f != "" {
			clean = append(clean, f)
		}
	}
	return clean, nil
}

func TruncateDiff(diff string, maxBytes int) string {
	if maxBytes <= 0 || len(diff) <= maxBytes {
		return diff
	}
	cut := diff[:maxBytes]
	if i := strings.LastIndex(cut, "\n"); i > 0 {
		cut = cut[:i]
	}
	return cut + "\n\n[... diff truncated, showing first " + fmt.Sprintf("%d", len(cut)) + " bytes ...]"
}
