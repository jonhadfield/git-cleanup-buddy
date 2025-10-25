package git

import (
	"testing"
	"time"

	"github.com/hadfielj/git-cleanup-buddy/internal/models"
)

func TestParseBranchMetadata(t *testing.T) {
	tests := []struct {
		name        string
		metadata    string
		wantCount   int
		wantErr     bool
		validateFn  func(*testing.T, []models.Branch)
	}{
		{
			name: "valid single branch",
			metadata: "feature/test|1609459200|John Doe|Add new feature",
			wantCount: 1,
			wantErr: false,
			validateFn: func(t *testing.T, branches []models.Branch) {
				if branches[0].Name != "feature/test" {
					t.Errorf("expected branch name 'feature/test', got '%s'", branches[0].Name)
				}
				if branches[0].Author != "John Doe" {
					t.Errorf("expected author 'John Doe', got '%s'", branches[0].Author)
				}
				if branches[0].CommitMessage != "Add new feature" {
					t.Errorf("expected message 'Add new feature', got '%s'", branches[0].CommitMessage)
				}
				expectedTime := time.Unix(1609459200, 0)
				if !branches[0].LastCommitDate.Equal(expectedTime) {
					t.Errorf("expected time %v, got %v", expectedTime, branches[0].LastCommitDate)
				}
			},
		},
		{
			name: "multiple branches",
			metadata: `main|1609459200|Alice|Initial commit
feature/auth|1609545600|Bob|Add authentication
bugfix/login|1609632000|Charlie|Fix login bug`,
			wantCount: 3,
			wantErr: false,
			validateFn: func(t *testing.T, branches []models.Branch) {
				if len(branches) != 3 {
					t.Fatalf("expected 3 branches, got %d", len(branches))
				}

				// Check first branch
				if branches[0].Name != "main" {
					t.Errorf("expected first branch 'main', got '%s'", branches[0].Name)
				}

				// Check second branch
				if branches[1].Name != "feature/auth" {
					t.Errorf("expected second branch 'feature/auth', got '%s'", branches[1].Name)
				}

				// Check third branch
				if branches[2].Name != "bugfix/login" {
					t.Errorf("expected third branch 'bugfix/login', got '%s'", branches[2].Name)
				}
			},
		},
		{
			name: "commit message with pipe character",
			metadata: "feature/test|1609459200|John Doe|Fix bug | Update docs",
			wantCount: 1,
			wantErr: false,
			validateFn: func(t *testing.T, branches []models.Branch) {
				if branches[0].CommitMessage != "Fix bug | Update docs" {
					t.Errorf("expected message 'Fix bug | Update docs', got '%s'", branches[0].CommitMessage)
				}
			},
		},
		{
			name: "empty metadata",
			metadata: "",
			wantCount: 0,
			wantErr: false,
		},
		{
			name: "whitespace only",
			metadata: "   \n\n   ",
			wantCount: 0,
			wantErr: false,
		},
		{
			name: "malformed line - missing fields",
			metadata: "feature/test|1609459200",
			wantCount: 0,
			wantErr: false,
		},
		{
			name: "invalid timestamp",
			metadata: "feature/test|invalid|John Doe|Test message",
			wantCount: 0,
			wantErr: true,
		},
		{
			name: "mixed valid and invalid lines",
			metadata: `main|1609459200|Alice|Initial commit
invalid-line
feature/auth|1609545600|Bob|Add authentication`,
			wantCount: 2,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			branches, err := ParseBranchMetadata(tt.metadata)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseBranchMetadata() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if len(branches) != tt.wantCount {
				t.Errorf("ParseBranchMetadata() got %d branches, want %d", len(branches), tt.wantCount)
			}

			if tt.validateFn != nil && !tt.wantErr {
				tt.validateFn(t, branches)
			}
		})
	}
}

func TestContainsString(t *testing.T) {
	tests := []struct {
		name  string
		slice []string
		str   string
		want  bool
	}{
		{
			name:  "string present",
			slice: []string{"main", "develop", "feature/test"},
			str:   "main",
			want:  true,
		},
		{
			name:  "string not present",
			slice: []string{"main", "develop", "feature/test"},
			str:   "master",
			want:  false,
		},
		{
			name:  "empty slice",
			slice: []string{},
			str:   "main",
			want:  false,
		},
		{
			name:  "nil slice",
			slice: nil,
			str:   "main",
			want:  false,
		},
		{
			name:  "empty string in slice",
			slice: []string{"", "main", "develop"},
			str:   "",
			want:  true,
		},
		{
			name:  "case sensitive",
			slice: []string{"Main", "DEVELOP"},
			str:   "main",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ContainsString(tt.slice, tt.str); got != tt.want {
				t.Errorf("ContainsString() = %v, want %v", got, tt.want)
			}
		})
	}
}
