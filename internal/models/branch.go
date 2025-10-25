package models

import "time"

// Category represents the classification of a branch
type Category int

const (
	CategoryAll Category = iota
	CategoryMerged
	CategoryRemoteDeleted
	CategoryStale
)

// String returns the string representation of a Category
func (c Category) String() string {
	switch c {
	case CategoryMerged:
		return "Merged"
	case CategoryRemoteDeleted:
		return "Remote Deleted"
	case CategoryStale:
		return "Stale"
	case CategoryAll:
		return "All Branches"
	default:
		return "Unknown"
	}
}

// Branch represents a git branch with metadata
type Branch struct {
	Name          string
	LastCommitDate time.Time
	Author        string
	CommitMessage string
	Category      Category
	IsProtected   bool
	IsSelected    bool
}
