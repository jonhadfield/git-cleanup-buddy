package git

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Client handles git command execution
type Client struct {
	RepoPath string
}

// NewClient creates a new Git client for the specified repository
func NewClient(repoPath string) (*Client, error) {
	absPath, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve repository path: %w", err)
	}

	// Verify this is a git repository
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = absPath
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("not a git repository: %s", absPath)
	}

	repoRoot := strings.TrimSpace(string(output))
	return &Client{RepoPath: repoRoot}, nil
}

// execGit executes a git command in the repository
func (c *Client) execGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = c.RepoPath
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git command failed: %s", string(exitErr.Stderr))
		}
		return "", err
	}
	return string(output), nil
}

// GetLocalBranches returns a list of all local branch names
func (c *Client) GetLocalBranches() ([]string, error) {
	output, err := c.execGit("branch", "--list", "--format=%(refname:short)")
	if err != nil {
		return nil, fmt.Errorf("failed to list branches: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	branches := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			branches = append(branches, line)
		}
	}
	return branches, nil
}

// GetBranchMetadata returns detailed metadata for all local branches
func (c *Client) GetBranchMetadata() (string, error) {
	// Format: refname|committerdate:unix|authorname|subject
	format := "%(refname:short)|%(committerdate:unix)|%(authorname)|%(subject)"
	output, err := c.execGit("for-each-ref", "--format="+format, "refs/heads/")
	if err != nil {
		return "", fmt.Errorf("failed to get branch metadata: %w", err)
	}
	return output, nil
}

// GetCurrentBranch returns the name of the currently checked out branch
func (c *Client) GetCurrentBranch() (string, error) {
	output, err := c.execGit("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(output), nil
}

// GetMergedBranches returns branches that have been merged into the base branch
func (c *Client) GetMergedBranches(baseBranch string) ([]string, error) {
	output, err := c.execGit("branch", "--merged", baseBranch, "--format=%(refname:short)")
	if err != nil {
		// If the base branch doesn't exist, return empty list (no merged branches)
		return []string{}, nil
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	branches := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && line != baseBranch {
			branches = append(branches, line)
		}
	}
	return branches, nil
}

// GetRemoteBranches returns a list of remote branch names
func (c *Client) GetRemoteBranches() ([]string, error) {
	output, err := c.execGit("branch", "-r", "--format=%(refname:short)")
	if err != nil {
		return nil, fmt.Errorf("failed to list remote branches: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	branches := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip HEAD and empty lines
		if line != "" && !strings.Contains(line, "HEAD") {
			// Remove "origin/" prefix
			parts := strings.SplitN(line, "/", 2)
			if len(parts) == 2 {
				branches = append(branches, parts[1])
			}
		}
	}
	return branches, nil
}

// DeleteBranch deletes the specified branch
func (c *Client) DeleteBranch(branchName string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := c.execGit("branch", flag, branchName)
	if err != nil {
		return fmt.Errorf("failed to delete branch %s: %w", branchName, err)
	}
	return nil
}

// GetDefaultBranch attempts to determine the default branch (main or master)
func (c *Client) GetDefaultBranch() (string, error) {
	// Try to get the default branch from the remote
	output, err := c.execGit("symbolic-ref", "refs/remotes/origin/HEAD")
	if err == nil {
		parts := strings.Split(strings.TrimSpace(output), "/")
		if len(parts) > 0 {
			return parts[len(parts)-1], nil
		}
	}

	// Fallback: check if main exists, otherwise use master
	branches, err := c.GetLocalBranches()
	if err != nil {
		return "main", nil // Default assumption
	}

	for _, branch := range branches {
		if branch == "main" {
			return "main", nil
		}
	}

	for _, branch := range branches {
		if branch == "master" {
			return "master", nil
		}
	}

	return "main", nil
}
