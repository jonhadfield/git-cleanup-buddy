package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/hadfielj/git-cleanup-buddy/internal/models"
	"github.com/rivo/tview"
)

// Sidebar represents the category navigation panel
type Sidebar struct {
	*tview.List
	categories       []CategoryItem
	onCategorySelect func(models.Category, bool) // category, switchFocus
	onShowInfo       func(models.Category)        // show info for category
	staleDays        int                          // for contextual info
}

// CategoryItem represents a category with its count
type CategoryItem struct {
	Category models.Category
	Count    int
}

// NewSidebar creates a new sidebar with categories
func NewSidebar(merged, remoteDeleted, stale, all, staleDays int) *Sidebar {
	list := tview.NewList().
		ShowSecondaryText(false).
		SetHighlightFullLine(true)

	sidebar := &Sidebar{
		List: list,
		categories: []CategoryItem{
			{Category: models.CategoryAll, Count: all},
			{Category: models.CategoryMerged, Count: merged},
			{Category: models.CategoryRemoteDeleted, Count: remoteDeleted},
			{Category: models.CategoryStale, Count: stale},
		},
		staleDays: staleDays,
	}

	sidebar.setupCategories()
	sidebar.setupInputHandling()
	sidebar.SetBorder(true).SetTitle(" Categories ")
	sidebar.SetBackgroundColor(tcell.ColorDefault)

	return sidebar
}

// setupCategories populates the sidebar with category items
func (s *Sidebar) setupCategories() {
	for i, cat := range s.categories {
		text := fmt.Sprintf("%s (%d)", cat.Category.String(), cat.Count)

		// AddItem with nil callback - we handle selection in setupInputHandling
		s.AddItem(text, "", 0, nil)

		// Highlight the first item by default
		if i == 0 {
			s.SetCurrentItem(0)
		}
	}

	// Set colors
	s.SetMainTextColor(tcell.ColorWhite)
	s.SetSelectedBackgroundColor(tcell.ColorTeal)
	s.SetSelectedTextColor(tcell.ColorBlack)
}

// setupInputHandling configures keyboard event handling for the sidebar
func (s *Sidebar) setupInputHandling() {
	// Handle Enter key with SetSelectedFunc (tview's List uses this for Enter/Space)
	s.SetSelectedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		if index >= 0 && index < len(s.categories) && s.onCategorySelect != nil {
			s.onCategorySelect(s.categories[index].Category, true) // true = switch focus
		}
	})

	// Handle 'i' key for info modal
	s.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Rune() {
		case 'i', 'I':
			// Show info about the current category
			idx := s.GetCurrentItem()
			if idx >= 0 && idx < len(s.categories) && s.onShowInfo != nil {
				s.onShowInfo(s.categories[idx].Category)
			}
			return nil
		}

		// Let tview handle arrow keys, Enter, and other navigation
		return event
	})

	// Also trigger on arrow key navigation for immediate feedback (no focus switch)
	s.SetChangedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		if index >= 0 && index < len(s.categories) && s.onCategorySelect != nil {
			s.onCategorySelect(s.categories[index].Category, false) // false = don't switch focus
		}
	})
}

// SetOnCategorySelect sets the callback for category selection
func (s *Sidebar) SetOnCategorySelect(handler func(models.Category, bool)) {
	s.onCategorySelect = handler
}

// SetOnShowInfo sets the callback for showing category info
func (s *Sidebar) SetOnShowInfo(handler func(models.Category)) {
	s.onShowInfo = handler
}

// GetCategoryInfo returns contextual information about a category
func (s *Sidebar) GetCategoryInfo(category models.Category) string {
	switch category {
	case models.CategoryAll:
		return "All Branches\n\nShows all local branches in the repository, regardless of their status."
	case models.CategoryMerged:
		return fmt.Sprintf("Merged Branches\n\nBranches that have been merged into the base branch.\n\nThese branches are typically safe to delete as their changes have already been incorporated.")
	case models.CategoryRemoteDeleted:
		return "Remote Deleted Branches\n\nLocal branches that no longer exist on the remote repository.\n\nThese were likely deleted by other team members after merging."
	case models.CategoryStale:
		return fmt.Sprintf("Stale Branches\n\nBranches not updated in the last %d days.\n\nThese may be abandoned work or finished features that were never merged.", s.staleDays)
	default:
		return "Unknown category"
	}
}

// GetSelectedCategory returns the currently selected category
func (s *Sidebar) GetSelectedCategory() models.Category {
	idx := s.GetCurrentItem()
	if idx >= 0 && idx < len(s.categories) {
		return s.categories[idx].Category
	}
	return models.CategoryAll
}

// UpdateCounts updates the category counts
func (s *Sidebar) UpdateCounts(merged, remoteDeleted, stale, all int) {
	// Save current selection
	currentItem := s.GetCurrentItem()

	s.categories = []CategoryItem{
		{Category: models.CategoryAll, Count: all},
		{Category: models.CategoryMerged, Count: merged},
		{Category: models.CategoryRemoteDeleted, Count: remoteDeleted},
		{Category: models.CategoryStale, Count: stale},
	}

	s.Clear()
	s.setupCategoriesWithSelection(currentItem)
}

// setupCategoriesWithSelection populates sidebar and restores selection
func (s *Sidebar) setupCategoriesWithSelection(selectedIndex int) {
	for _, cat := range s.categories {
		text := fmt.Sprintf("%s (%d)", cat.Category.String(), cat.Count)
		s.AddItem(text, "", 0, nil)
	}

	// Restore previous selection, or default to first item
	if selectedIndex >= 0 && selectedIndex < len(s.categories) {
		s.SetCurrentItem(selectedIndex)
	} else {
		s.SetCurrentItem(0)
	}

	// Set colors
	s.SetMainTextColor(tcell.ColorWhite)
	s.SetSelectedBackgroundColor(tcell.ColorTeal)
	s.SetSelectedTextColor(tcell.ColorBlack)
}
