package git

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hadfielj/git-cleanup-buddy/internal/models"
)

// ParseBranchMetadata parses the output from for-each-ref and returns Branch objects
func ParseBranchMetadata(metadata string) ([]models.Branch, error) {
	lines := strings.Split(strings.TrimSpace(metadata), "\n")
	branches := make([]models.Branch, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 4)
		if len(parts) != 4 {
			continue // Skip malformed lines
		}

		name := parts[0]
		timestampStr := parts[1]
		author := parts[2]
		message := parts[3]

		// Parse timestamp
		timestamp, err := strconv.ParseInt(timestampStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse timestamp for branch %s: %w", name, err)
		}

		branch := models.Branch{
			Name:           name,
			LastCommitDate: time.Unix(timestamp, 0),
			Author:         author,
			CommitMessage:  message,
			Category:       models.CategoryAll,
			IsProtected:    false,
			IsSelected:     false,
		}

		branches = append(branches, branch)
	}

	return branches, nil
}

// ContainsString checks if a string slice contains a specific string
func ContainsString(slice []string, str string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}
