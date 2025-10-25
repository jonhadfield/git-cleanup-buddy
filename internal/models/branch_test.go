package models

import "testing"

func TestCategoryString(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		want     string
	}{
		{
			name:     "CategoryAll",
			category: CategoryAll,
			want:     "All Branches",
		},
		{
			name:     "CategoryMerged",
			category: CategoryMerged,
			want:     "Merged",
		},
		{
			name:     "CategoryRemoteDeleted",
			category: CategoryRemoteDeleted,
			want:     "Remote Deleted",
		},
		{
			name:     "CategoryStale",
			category: CategoryStale,
			want:     "Stale",
		},
		{
			name:     "Invalid category",
			category: Category(999),
			want:     "Unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.category.String(); got != tt.want {
				t.Errorf("Category.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCategoryConstants(t *testing.T) {
	// Ensure category constants have expected values (iota ordering)
	if CategoryAll != 0 {
		t.Errorf("CategoryAll should be 0, got %d", CategoryAll)
	}
	if CategoryMerged != 1 {
		t.Errorf("CategoryMerged should be 1, got %d", CategoryMerged)
	}
	if CategoryRemoteDeleted != 2 {
		t.Errorf("CategoryRemoteDeleted should be 2, got %d", CategoryRemoteDeleted)
	}
	if CategoryStale != 3 {
		t.Errorf("CategoryStale should be 3, got %d", CategoryStale)
	}
}
