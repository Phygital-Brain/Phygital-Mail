package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
)

// starPath is the GitHub API path of the user's star on Phygital Mail's repository.
const starPath = "user/starred/Phygital-Brain/phygital-mail"

// ghPath finds the GitHub CLI: on PATH, else where its installers put it,
// as an app opened from the Finder gets only the system's PATH; "" without.
var ghPath = func() string {
	if p, err := exec.LookPath("gh"); err == nil {
		return p
	}
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin", "/home/linuxbrew/.linuxbrew/bin"}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "bin"), filepath.Join(home, "bin"))
	}
	for _, d := range dirs {
		if p, err := exec.LookPath(filepath.Join(d, "gh")); err == nil {
			return p
		}
	}
	return ""
}

// gh runs the GitHub CLI's api command; err is set when it is missing.
func gh(ctx context.Context, args ...string) (stderr string, err error) {
	p := ghPath()
	if p == "" {
		return "", exec.ErrNotFound
	}
	var buf bytes.Buffer
	cmd := exec.CommandContext(ctx, p, append([]string{"api"}, args...)...)
	cmd.Stderr = &buf
	noConsole(cmd)
	err = cmd.Run()
	return buf.String(), err
}

// RepoStarred is off in Phygital Mail: it never asks GitHub about the user's stars.
func (*platform) RepoStarred(ctx context.Context) (starred, ok bool) {
	return false, false
}

// StarRepo is off in Phygital Mail.
func (*platform) StarRepo(ctx context.Context) error {
	return exec.ErrNotFound
}
