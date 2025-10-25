package scanner

import (
	"fmt"
	"time"

	"github.com/hadfielj/git-cleanup-buddy/internal/git"
	"github.com/hadfielj/git-cleanup-buddy/internal/models"
)

// Scanner orchestrates branch scanning and categorization
type Scanner struct {
	client       *git.Client
	baseBranch   string
	staleDays    int
	protectedList []string
}

// NewScanner creates a new branch scanner
func NewScanner(client *git.Client, baseBranch string, staleDays int, protectedBranches []string) *Scanner {
	return &Scanner{
		client:       client,
		baseBranch:   baseBranch,
		staleDays:    staleDays,
		protectedList: protectedBranches,
	}
}

// ScanResult contains the categorized branches
type ScanResult struct {
	AllBranches      []models.Branch
	MergedBranches   []models.Branch
	RemoteDeleted    []models.Branch
	StaleBranches    []models.Branch
	CurrentBranch    string
}

// Scan performs a complete repository scan and categorizes branches
func (s *Scanner) Scan() (*ScanResult, error) {
	// Get current branch for protection
	currentBranch, err := s.client.GetCurrentBranch()
	if err != nil {
		return nil, fmt.Errorf("failed to get current branch: %w", err)
	}

	// Get all branch metadata
	metadata, err := s.client.GetBranchMetadata()
	if err != nil {
		return nil, fmt.Errorf("failed to get branch metadata: %w", err)
	}

	branches, err := git.ParseBranchMetadata(metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to parse branch metadata: %w", err)
	}

	// Get merged branches
	mergedNames, err := s.client.GetMergedBranches(s.baseBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to get merged branches: %w", err)
	}

	// Get remote branches
	remoteBranches, err := s.client.GetRemoteBranches()
	if err != nil {
		// If remote fetch fails, continue without remote-deleted detection
		remoteBranches = []string{}
	}
	// Only check for remote-deleted branches if we actually have remotes
	hasRemotes := len(remoteBranches) > 0

	// Categorize branches
	result := &ScanResult{
		AllBranches:      make([]models.Branch, 0, len(branches)),
		MergedBranches:   make([]models.Branch, 0),
		RemoteDeleted:    make([]models.Branch, 0),
		StaleBranches:    make([]models.Branch, 0),
		CurrentBranch:    currentBranch,
	}

	staleThreshold := time.Now().AddDate(0, 0, -s.staleDays)

	for _, branch := range branches {
		// Check if protected
		branch.IsProtected = s.isProtected(branch.Name, currentBranch)

		// Categorize
		isMerged := git.ContainsString(mergedNames, branch.Name)
		// Only check for remote-deleted if we have remotes
		isRemoteDeleted := hasRemotes && !git.ContainsString(remoteBranches, branch.Name) && branch.Name != s.baseBranch
		isStale := branch.LastCommitDate.Before(staleThreshold)

		// Assign primary category (priority: merged > remote-deleted > stale)
		if isMerged {
			branch.Category = models.CategoryMerged
			result.MergedBranches = append(result.MergedBranches, branch)
		} else if isRemoteDeleted {
			branch.Category = models.CategoryRemoteDeleted
			result.RemoteDeleted = append(result.RemoteDeleted, branch)
		} else if isStale {
			branch.Category = models.CategoryStale
			result.StaleBranches = append(result.StaleBranches, branch)
		}

		result.AllBranches = append(result.AllBranches, branch)
	}

	return result, nil
}

// isProtected checks if a branch should be protected from deletion
func (s *Scanner) isProtected(branchName, currentBranch string) bool {
	// Current branch is always protected
	if branchName == currentBranch {
		return true
	}

	// Base branch is protected
	if branchName == s.baseBranch {
		return true
	}

	// Check against protected list
	for _, protected := range s.protectedList {
		if branchName == protected {
			return true
		}
	}

	return false
}

// StaleDays returns the configured stale days threshold
func (s *Scanner) StaleDays() int {
	return s.staleDays
}
