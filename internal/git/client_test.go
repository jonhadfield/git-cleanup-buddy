package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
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

// createBranch creates a new branch in the repo
func createBranch(t *testing.T, repoPath, branchName string) {
	t.Helper()

	cmd := exec.Command("git", "checkout", "-b", branchName)
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to create branch %s: %v", branchName, err)
	}

	// Switch back to initial branch
	cmd = exec.Command("git", "checkout", "-")
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to checkout previous branch: %v", err)
	}
}

// createCommitOnBranch creates a commit on a specific branch
func createCommitOnBranch(t *testing.T, repoPath, branchName, message string) {
	t.Helper()

	cmd := exec.Command("git", "checkout", branchName)
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to checkout branch %s: %v", branchName, err)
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

	cmd = exec.Command("git", "commit", "-m", message)
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to commit: %v", err)
	}
}

func TestNewClient(t *testing.T) {
	t.Run("valid repository", func(t *testing.T) {
		repoPath := createTestRepo(t)

		client, err := NewClient(repoPath)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		if client == nil {
			t.Fatal("NewClient() returned nil client")
		}

		if client.RepoPath == "" {
			t.Error("client.RepoPath is empty")
		}
	})

	t.Run("non-existent directory", func(t *testing.T) {
		_, err := NewClient("/nonexistent/path/to/repo")
		if err == nil {
			t.Error("NewClient() expected error for non-existent path, got nil")
		}
	})

	t.Run("non-git directory", func(t *testing.T) {
		tmpDir := t.TempDir()

		_, err := NewClient(tmpDir)
		if err == nil {
			t.Error("NewClient() expected error for non-git directory, got nil")
		}
	})
}

func TestGetLocalBranches(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	// Create some branches
	createBranch(t, repoPath, "feature/test1")
	createBranch(t, repoPath, "feature/test2")
	createBranch(t, repoPath, "bugfix/issue123")

	branches, err := client.GetLocalBranches()
	if err != nil {
		t.Fatalf("GetLocalBranches() error = %v", err)
	}

	// Should have master/main + 3 created branches
	if len(branches) < 4 {
		t.Errorf("GetLocalBranches() got %d branches, want at least 4", len(branches))
	}

	// Check that our created branches are present
	expected := []string{"feature/test1", "feature/test2", "bugfix/issue123"}
	for _, exp := range expected {
		found := false
		for _, branch := range branches {
			if branch == exp {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected branch %s not found in %v", exp, branches)
		}
	}
}

func TestGetCurrentBranch(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	// Create and checkout a new branch
	createBranch(t, repoPath, "test-branch")
	cmd := exec.Command("git", "checkout", "test-branch")
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to checkout branch: %v", err)
	}

	current, err := client.GetCurrentBranch()
	if err != nil {
		t.Fatalf("GetCurrentBranch() error = %v", err)
	}

	if current != "test-branch" {
		t.Errorf("GetCurrentBranch() = %v, want test-branch", current)
	}
}

func TestGetMergedBranches(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	// Get the initial branch name (master or main)
	initialBranch, err := client.GetCurrentBranch()
	if err != nil {
		t.Fatalf("GetCurrentBranch() error = %v", err)
	}

	// Create a branch and merge it
	createBranch(t, repoPath, "feature/merged")
	createCommitOnBranch(t, repoPath, "feature/merged", "Add feature")

	// Switch back to initial branch
	cmd := exec.Command("git", "checkout", initialBranch)
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to checkout %s: %v", initialBranch, err)
	}

	// Merge the feature branch
	cmd = exec.Command("git", "merge", "--no-ff", "feature/merged", "-m", "Merge feature")
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to merge: %v", err)
	}

	// Get merged branches
	merged, err := client.GetMergedBranches(initialBranch)
	if err != nil {
		t.Fatalf("GetMergedBranches() error = %v", err)
	}

	// Check that feature/merged is in the list
	found := false
	for _, branch := range merged {
		if branch == "feature/merged" {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("Expected 'feature/merged' in merged branches, got %v", merged)
	}
}

func TestGetMergedBranches_NonExistentBaseBranch(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	// Try to get merged branches with non-existent base
	merged, err := client.GetMergedBranches("nonexistent-branch")
	if err != nil {
		t.Fatalf("GetMergedBranches() error = %v, expected nil", err)
	}

	// Should return empty list
	if len(merged) != 0 {
		t.Errorf("GetMergedBranches() with non-existent base should return empty list, got %d branches", len(merged))
	}
}

func TestDeleteBranch(t *testing.T) {
	t.Run("delete unmerged branch with force", func(t *testing.T) {
		repoPath := createTestRepo(t)
		client, err := NewClient(repoPath)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		createBranch(t, repoPath, "feature/delete-me")

		err = client.DeleteBranch("feature/delete-me", true)
		if err != nil {
			t.Errorf("DeleteBranch(force=true) error = %v", err)
		}

		// Verify branch is deleted
		branches, _ := client.GetLocalBranches()
		for _, branch := range branches {
			if branch == "feature/delete-me" {
				t.Error("Branch should have been deleted")
			}
		}
	})

	t.Run("delete merged branch without force", func(t *testing.T) {
		repoPath := createTestRepo(t)
		client, err := NewClient(repoPath)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		initialBranch, _ := client.GetCurrentBranch()

		createBranch(t, repoPath, "feature/merged-delete")
		createCommitOnBranch(t, repoPath, "feature/merged-delete", "Test commit")

		// Merge it
		cmd := exec.Command("git", "checkout", initialBranch)
		cmd.Dir = repoPath
		cmd.Run()

		cmd = exec.Command("git", "merge", "--no-ff", "feature/merged-delete", "-m", "Merge")
		cmd.Dir = repoPath
		if err := cmd.Run(); err != nil {
			t.Fatalf("failed to merge: %v", err)
		}

		err = client.DeleteBranch("feature/merged-delete", false)
		if err != nil {
			t.Errorf("DeleteBranch(force=false) error = %v", err)
		}

		// Verify branch is deleted
		branches, _ := client.GetLocalBranches()
		for _, branch := range branches {
			if branch == "feature/merged-delete" {
				t.Error("Branch should have been deleted")
			}
		}
	})

	t.Run("delete non-existent branch", func(t *testing.T) {
		repoPath := createTestRepo(t)
		client, err := NewClient(repoPath)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		err = client.DeleteBranch("non-existent-branch", true)
		if err == nil {
			t.Error("DeleteBranch() expected error for non-existent branch, got nil")
		}
	})
}

func TestGetBranchMetadata(t *testing.T) {
	repoPath := createTestRepo(t)
	client, err := NewClient(repoPath)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	createBranch(t, repoPath, "feature/test")
	createCommitOnBranch(t, repoPath, "feature/test", "Test commit message")

	// Add a small delay to ensure commit timestamp is set
	time.Sleep(100 * time.Millisecond)

	metadata, err := client.GetBranchMetadata()
	if err != nil {
		t.Fatalf("GetBranchMetadata() error = %v", err)
	}

	if metadata == "" {
		t.Error("GetBranchMetadata() returned empty string")
	}

	// Should contain pipe-separated format
	if !contains(metadata, "|") {
		t.Error("GetBranchMetadata() should contain pipe separators")
	}

	// Should contain our test branch
	if !contains(metadata, "feature/test") {
		t.Error("GetBranchMetadata() should contain 'feature/test' branch")
	}
}

func TestGetDefaultBranch(t *testing.T) {
	t.Run("repository with main branch", func(t *testing.T) {
		repoPath := createTestRepo(t)
		client, err := NewClient(repoPath)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		defaultBranch, err := client.GetDefaultBranch()
		if err != nil {
			t.Fatalf("GetDefaultBranch() error = %v", err)
		}

		// Should return either main or master depending on git version
		if defaultBranch != "main" && defaultBranch != "master" {
			t.Errorf("GetDefaultBranch() = %v, want 'main' or 'master'", defaultBranch)
		}
	})
}

// Helper function
func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsSubstring(s, substr)))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
