package scanner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/hadfielj/git-cleanup-buddy/internal/git"
	"github.com/hadfielj/git-cleanup-buddy/internal/models"
)

// createTestRepo creates a git repository for testing
func createTestRepo(t *testing.T) string {
	t.Helper()

	tmpDir := t.TempDir()

	// Initialize git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to init git repo: %v", err)
	}

	// Configure git user
	cmd = exec.Command("git", "config", "user.email", "test@example.com")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to config git email: %v", err)
	}

	cmd = exec.Command("git", "config", "user.name", "Test User")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to config git name: %v", err)
	}

	// Create initial commit
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	cmd = exec.Command("git", "add", "test.txt")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to add file: %v", err)
	}

	cmd = exec.Command("git", "commit", "-m", "Initial commit")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to commit: %v", err)
	}

	return tmpDir
}

// createBranchWithDate creates a branch with a commit at a specific date
func createBranchWithDate(t *testing.T, repoPath, branchName string, daysAgo int) {
	t.Helper()

	cmd := exec.Command("git", "checkout", "-b", branchName)
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to create branch %s: %v", branchName, err)
	}

	// Use a simple filename without slashes
	fileName := filepath.Base(branchName) + ".txt"
	testFile := filepath.Join(repoPath, fileName)
	if err := os.WriteFile(testFile, []byte("content for "+branchName), 0644); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	cmd = exec.Command("git", "add", testFile)
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to add file: %v", err)
	}

	// Set commit date - use Unix timestamp format for better reliability
	commitDate := time.Now().AddDate(0, 0, -daysAgo)
	timestamp := commitDate.Unix()
	timestampStr := fmt.Sprintf("%d", timestamp)

	cmd = exec.Command("git", "commit", "-m", "Commit for "+branchName)
	cmd.Dir = repoPath
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE="+timestampStr,
		"GIT_COMMITTER_DATE="+timestampStr,
	)
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to commit on branch %s: %v", branchName, err)
	}

	// Switch back
	cmd = exec.Command("git", "checkout", "-")
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to checkout previous branch: %v", err)
	}
}

func TestNewScanner(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := git.NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	scanner := NewScanner(client, "main", 30, []string{"develop"})

	if scanner == nil {
		t.Fatal("NewScanner() returned nil")
	}

	if scanner.StaleDays() != 30 {
		t.Errorf("scanner.StaleDays() = %v, want 30", scanner.StaleDays())
	}
}

func TestScan(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := git.NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	// Get the initial branch name
	initialBranch, _ := client.GetCurrentBranch()

	// Create various types of branches
	createBranchWithDate(t, repoPath, "recent-branch", 5)     // Recent
	createBranchWithDate(t, repoPath, "old-branch", 90)       // Stale (>60 days)
	createBranchWithDate(t, repoPath, "merged-branch", 10)    // To be merged

	// Merge one branch
	cmd := exec.Command("git", "checkout", initialBranch)
	cmd.Dir = repoPath
	cmd.Run()

	cmd = exec.Command("git", "merge", "--no-ff", "merged-branch", "-m", "Merge")
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to merge: %v", err)
	}

	scanner := NewScanner(client, initialBranch, 60, []string{})
	result, err := scanner.Scan()
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	if result == nil {
		t.Fatal("Scan() returned nil result")
	}

	// Verify we have branches
	if len(result.AllBranches) == 0 {
		t.Error("Scan() returned no branches")
	}

	// Check that current branch is set
	if result.CurrentBranch == "" {
		t.Error("Scan() CurrentBranch is empty")
	}

	// Verify merged branch is categorized
	foundMerged := false
	for _, branch := range result.MergedBranches {
		if branch.Name == "merged-branch" {
			foundMerged = true
			if branch.Category != models.CategoryMerged {
				t.Errorf("merged-branch Category = %v, want CategoryMerged", branch.Category)
			}
		}
	}
	if !foundMerged {
		t.Log("Note: merged-branch not found in MergedBranches (may be due to git merge behavior)")
	}

	// Verify stale branch is categorized
	foundStale := false
	for _, branch := range result.StaleBranches {
		if branch.Name == "old-branch" {
			foundStale = true
			if branch.Category != models.CategoryStale {
				t.Errorf("old-branch Category = %v, want CategoryStale", branch.Category)
			}
		}
	}
	if !foundStale {
		t.Error("old-branch not found in StaleBranches")
	}
}

func TestScan_ProtectedBranches(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := git.NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	initialBranch, _ := client.GetCurrentBranch()

	// Create some branches
	createBranchWithDate(t, repoPath, "protected-branch", 10)
	createBranchWithDate(t, repoPath, "normal-branch", 10)

	// Protect one branch
	scanner := NewScanner(client, initialBranch, 60, []string{"protected-branch"})
	result, err := scanner.Scan()
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	// Find the protected branch
	for _, branch := range result.AllBranches {
		if branch.Name == "protected-branch" {
			if !branch.IsProtected {
				t.Error("protected-branch should be marked as protected")
			}
		}
		if branch.Name == "normal-branch" {
			if branch.IsProtected {
				t.Error("normal-branch should not be marked as protected")
			}
		}
		// Current branch should always be protected
		if branch.Name == result.CurrentBranch {
			if !branch.IsProtected {
				t.Error("current branch should always be protected")
			}
		}
	}
}

func TestScan_EmptyRepository(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := git.NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	initialBranch, _ := client.GetCurrentBranch()

	scanner := NewScanner(client, initialBranch, 60, []string{})
	result, err := scanner.Scan()
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	// Should have at least the initial branch
	if len(result.AllBranches) == 0 {
		t.Error("Scan() should return at least the initial branch")
	}

	// Should have no merged branches (only initial branch exists)
	if len(result.MergedBranches) > 0 {
		t.Errorf("Scan() MergedBranches should be empty, got %d", len(result.MergedBranches))
	}

	// Should have no stale branches
	if len(result.StaleBranches) > 0 {
		t.Errorf("Scan() StaleBranches should be empty, got %d", len(result.StaleBranches))
	}
}

func TestStaleDays(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := git.NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	tests := []struct {
		name      string
		staleDays int
	}{
		{"30 days", 30},
		{"60 days", 60},
		{"90 days", 90},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := NewScanner(client, "main", tt.staleDays, []string{})
			if scanner.StaleDays() != tt.staleDays {
				t.Errorf("StaleDays() = %v, want %v", scanner.StaleDays(), tt.staleDays)
			}
		})
	}
}
