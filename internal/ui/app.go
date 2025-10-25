package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/hadfielj/git-cleanup-buddy/internal/git"
	"github.com/hadfielj/git-cleanup-buddy/internal/models"
	"github.com/hadfielj/git-cleanup-buddy/internal/scanner"
	"github.com/rivo/tview"
)

// App represents the TUI application
type App struct {
	tviewApp           *tview.Application
	scanResult         *scanner.ScanResult
	table              *tview.Table
	sidebar            *Sidebar
	repoPath           string
	pages              *tview.Pages
	currentCategory    models.Category
	filteredBranches   []models.Branch
	gitClient          *git.Client
	dryRun             bool
	onBranchDeleted    func()
	searchFilter       string
	sortMode           string // "name", "date", "author"
	scanner            *scanner.Scanner
	footer             *tview.TextView
	mainFlex           *tview.Flex      // Main flex container for focus management
	updatingSidebar    bool            // Flag to prevent recursive updates
	preserveTableRow   int             // Row to preserve after sidebar update
	previousFocus      tview.Primitive // Track focus before modal
	modalDepth         int             // Track nested modals
	pendingBranchRemoval string        // Branch to remove after modal closes
}

// NewApp creates a new TUI application
func NewApp(scanResult *scanner.ScanResult, repoPath string, gitClient *git.Client, dryRun bool, scnr *scanner.Scanner) *App {
	app := &App{
		tviewApp:         tview.NewApplication(),
		scanResult:       scanResult,
		repoPath:         repoPath,
		pages:            tview.NewPages(),
		currentCategory:  models.CategoryAll,
		filteredBranches: scanResult.AllBranches,
		gitClient:        gitClient,
		dryRun:           dryRun,
		sortMode:         "date",
		scanner:          scnr,
	}

	app.setupUI()
	return app
}

// setupUI initializes the user interface
func (a *App) setupUI() {
	// Create the main layout
	a.mainFlex = tview.NewFlex().SetDirection(tview.FlexRow)
	mainFlex := a.mainFlex // Keep local variable for existing code

	// Header
	headerText := fmt.Sprintf(" git-cleanup-buddy [Repo: %s]", a.repoPath)
	if a.dryRun {
		headerText += " [DRY-RUN MODE]"
	}
	header := tview.NewTextView().
		SetText(headerText).
		SetTextColor(tcell.ColorTeal).
		SetBackgroundColor(tcell.ColorBlack)
	mainFlex.AddItem(header, 1, 0, false)

	// Create horizontal flex for sidebar and content
	contentFlex := tview.NewFlex().SetDirection(tview.FlexColumn)

	// Sidebar
	a.sidebar = NewSidebar(
		len(a.scanResult.MergedBranches),
		len(a.scanResult.RemoteDeleted),
		len(a.scanResult.StaleBranches),
		len(a.scanResult.AllBranches),
		a.scanner.StaleDays(), // pass stale days for contextual info
	)

	a.sidebar.SetOnCategorySelect(func(category models.Category, switchFocus bool) {
		// If we're updating sidebar during deletion, skip filtering - we'll do it manually
		if !a.updatingSidebar {
			a.filterByCategoryWithFocus(category, switchFocus)
		}
	})

	a.sidebar.SetOnShowInfo(func(category models.Category) {
		info := a.sidebar.GetCategoryInfo(category)
		a.ShowInfoModal("Category Information", info)
	})

	contentFlex.AddItem(a.sidebar, 25, 0, true)

	// Branch list table
	a.table = tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false)

	a.table.SetBorder(true).SetTitle(" Branches ")
	a.table.SetBorderColor(tcell.ColorGray)
	a.populateTable()

	contentFlex.AddItem(a.table, 0, 1, true)

	mainFlex.AddItem(contentFlex, 0, 1, true)

	// Footer (context-aware)
	a.footer = tview.NewTextView()
	a.footer.SetTextColor(tcell.ColorYellow).SetBackgroundColor(tcell.ColorBlack)
	a.updateFooter() // Initial footer text
	mainFlex.AddItem(a.footer, 3, 0, false)

	// Set up key bindings
	mainFlex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab:
			// Switch focus between sidebar and table
			if a.tviewApp.GetFocus() == a.sidebar {
				a.tviewApp.SetFocus(a.table)
			} else {
				a.tviewApp.SetFocus(a.sidebar)
			}
			a.updateFooter() // Update footer for new context
			return nil
		case tcell.KeyLeft:
			// Focus on Categories pane
			a.tviewApp.SetFocus(a.sidebar)
			a.updateFooter()
			return nil
		case tcell.KeyRight:
			// Focus on Branches pane
			a.tviewApp.SetFocus(a.table)
			a.updateFooter()
			return nil
		case tcell.KeyEnter:
			// Show branch details (only if table has focus)
			// If sidebar has focus, let it handle Enter
			if a.tviewApp.GetFocus() == a.table {
				a.showBranchDetails()
				return nil
			}
			// Pass through to sidebar
			return event
		}

		switch event.Rune() {
		case 'q', 'Q':
			a.tviewApp.Stop()
			return nil
		case 'd', 'D':
			// Delete current branch (only if table has focus)
			if a.tviewApp.GetFocus() == a.table {
				a.handleDeleteBranch()
			}
			return nil
		case ' ':
			// Toggle selection (only if table has focus)
			if a.tviewApp.GetFocus() == a.table {
				a.toggleBranchSelection()
			}
			return nil
		case 'x', 'X':
			// Bulk delete selected branches (only if table has focus)
			if a.tviewApp.GetFocus() == a.table {
				a.handleBulkDelete()
			}
			return nil
		case '/':
			// Open search dialog
			a.showSearchDialog()
			return nil
		case 's', 'S':
			// Cycle sort mode
			a.cycleSortMode()
			return nil
		case 'r', 'R':
			// Refresh repository scan
			a.refreshScan()
			return nil
		}
		return event
	})

	a.pages.AddPage("main", mainFlex, true, true)
	a.tviewApp.SetRoot(a.pages, true).SetFocus(a.sidebar)
	a.updateFocusStyles() // Set initial focus styling
}

// populateTable fills the table with branch data
func (a *App) populateTable() {
	// Clear existing content
	a.table.Clear()

	// If no branches match, show a message instead of empty table
	if len(a.filteredBranches) == 0 {
		messageCell := tview.NewTableCell(fmt.Sprintf("No branches in %s category", a.currentCategory.String())).
			SetTextColor(tcell.ColorGray).
			SetAlign(tview.AlignCenter)
		a.table.SetCell(0, 0, messageCell)
		return
	}

	// Add header row
	headers := []string{"☐", "Branch Name", "Last Updated", "Author", "Message"}
	for col, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetAttributes(tcell.AttrBold)
		a.table.SetCell(0, col, cell)
	}

	// Add branch rows
	for row, branch := range a.filteredBranches {
		rowNum := row + 1

		// Determine color based on category and protection
		var nameColor tcell.Color
		if branch.IsProtected {
			nameColor = tcell.ColorRed
		} else {
			switch branch.Category {
			case models.CategoryMerged:
				nameColor = tcell.ColorGreen
			case models.CategoryRemoteDeleted:
				nameColor = tcell.ColorYellow
			case models.CategoryStale:
				nameColor = tcell.ColorOrange
			default:
				nameColor = tcell.ColorWhite
			}
		}

		// Selection checkbox
		checkbox := "☐"
		if branch.IsSelected {
			checkbox = "☑"
		}
		checkboxCell := tview.NewTableCell(checkbox).
			SetTextColor(tcell.ColorWhite).
			SetAlign(tview.AlignCenter)
		a.table.SetCell(rowNum, 0, checkboxCell)

		// Branch name with protection indicator
		branchName := branch.Name
		if branch.IsProtected {
			branchName = "🔒 " + branchName
		}
		nameCell := tview.NewTableCell(branchName).
			SetTextColor(nameColor).
			SetAlign(tview.AlignLeft)
		a.table.SetCell(rowNum, 1, nameCell)

		// Last updated
		dateStr := branch.LastCommitDate.Format("2006-01-02")
		dateCell := tview.NewTableCell(dateStr).
			SetTextColor(tcell.ColorGray).
			SetAlign(tview.AlignLeft)
		a.table.SetCell(rowNum, 2, dateCell)

		// Author
		authorCell := tview.NewTableCell(branch.Author).
			SetTextColor(tcell.ColorGray).
			SetAlign(tview.AlignLeft)
		a.table.SetCell(rowNum, 3, authorCell)

		// Commit message (truncated)
		message := branch.CommitMessage
		if len(message) > 50 {
			message = message[:47] + "..."
		}
		messageCell := tview.NewTableCell(message).
			SetTextColor(tcell.ColorGray).
			SetAlign(tview.AlignLeft)
		a.table.SetCell(rowNum, 4, messageCell)
	}

	// Set column widths
	a.table.SetFixed(1, 0)
}

// filterByCategory filters branches based on selected category
func (a *App) filterByCategory(category models.Category) {
	a.filterByCategoryWithFocus(category, false)
}

// filterByCategoryWithFocus filters branches and optionally switches focus to table
func (a *App) filterByCategoryWithFocus(category models.Category, switchFocus bool) {
	a.currentCategory = category

	switch category {
	case models.CategoryMerged:
		a.filteredBranches = a.scanResult.MergedBranches
	case models.CategoryRemoteDeleted:
		a.filteredBranches = a.scanResult.RemoteDeleted
	case models.CategoryStale:
		a.filteredBranches = a.scanResult.StaleBranches
	case models.CategoryAll:
		a.filteredBranches = a.scanResult.AllBranches
	default:
		a.filteredBranches = a.scanResult.AllBranches
	}

	a.applySearchAndSort()
	a.populateTable()

	if switchFocus {
		a.tviewApp.SetFocus(a.table)
		a.updateFooter() // Update footer when focus switches
	}
}

// applySearchAndSort applies search filter and sorting to filtered branches
func (a *App) applySearchAndSort() {
	// Apply search filter
	if a.searchFilter != "" {
		filtered := make([]models.Branch, 0)
		for _, branch := range a.filteredBranches {
			if contains(branch.Name, a.searchFilter) {
				filtered = append(filtered, branch)
			}
		}
		a.filteredBranches = filtered
	}

	// Apply sorting
	a.sortBranches()
}

// contains performs case-insensitive substring search
func contains(str, substr string) bool {
	return len(str) >= len(substr) &&
		(str == substr || len(substr) == 0 ||
		 indexOf(str, substr) >= 0)
}

// indexOf performs case-insensitive substring search
func indexOf(str, substr string) int {
	str = toLower(str)
	substr = toLower(substr)
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// toLower converts string to lowercase
func toLower(s string) string {
	result := make([]rune, len(s))
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			result[i] = r + 32
		} else {
			result[i] = r
		}
	}
	return string(result)
}

// handleDeleteBranch handles deletion of the currently selected branch
func (a *App) handleDeleteBranch() {
	row, _ := a.table.GetSelection()
	if row <= 0 || row > len(a.filteredBranches) {
		return
	}

	branch := a.filteredBranches[row-1]

	// Check if protected
	if branch.IsProtected {
		a.ShowErrorModal("Cannot Delete",
			fmt.Sprintf("Branch '%s' is protected and cannot be deleted.\n\nProtected branches:\n- Current branch\n- Base branch\n- Configured protected branches",
			branch.Name))
		return
	}

	// Dry-run mode
	if a.dryRun {
		a.ShowDryRunModal(branch.Name)
		return
	}

	// Explicitly save that we're on the table before showing modal
	a.previousFocus = a.table

	// Show confirmation
	a.ShowConfirmationModal("Confirm Delete",
		fmt.Sprintf("Delete branch '%s'?\n\nLast commit: %s\nAuthor: %s",
			branch.Name,
			branch.LastCommitDate.Format("2006-01-02"),
			branch.Author),
		func() {
			// Perform deletion
			// Use force delete for remote-deleted and stale branches
			force := branch.Category == models.CategoryRemoteDeleted || branch.Category == models.CategoryStale
			if err := a.gitClient.DeleteBranch(branch.Name, force); err != nil {
				// Don't show error modal as nested - just return
				// The confirmation modal will close normally
				return
			}
			// Store the branch to remove - it will be handled after modal closes
			a.pendingBranchRemoval = branch.Name
		})
}

// removeBranchFromView removes a branch from the current view after deletion
func (a *App) removeBranchFromView(branchName string) {
	// Get current row before removing
	currentRow, _ := a.table.GetSelection()

	// Remove from filtered branches
	newFiltered := make([]models.Branch, 0, len(a.filteredBranches))
	for _, b := range a.filteredBranches {
		if b.Name != branchName {
			newFiltered = append(newFiltered, b)
		}
	}
	a.filteredBranches = newFiltered

	// Remove from scan result
	a.scanResult.AllBranches = removeBranch(a.scanResult.AllBranches, branchName)
	a.scanResult.MergedBranches = removeBranch(a.scanResult.MergedBranches, branchName)
	a.scanResult.RemoteDeleted = removeBranch(a.scanResult.RemoteDeleted, branchName)
	a.scanResult.StaleBranches = removeBranch(a.scanResult.StaleBranches, branchName)

	// Set flag to prevent sidebar callback from filtering
	a.updatingSidebar = true

	// Update sidebar counts (this will trigger SetChangedFunc but we'll ignore it)
	a.sidebar.UpdateCounts(
		len(a.scanResult.MergedBranches),
		len(a.scanResult.RemoteDeleted),
		len(a.scanResult.StaleBranches),
		len(a.scanResult.AllBranches),
	)

	a.updatingSidebar = false

	// Refresh table
	a.populateTable()

	// Restore selection to the same row (or last row if we deleted the last item)
	// Row 0 is header, so data rows start at 1
	if currentRow > 0 {
		maxRow := len(a.filteredBranches) // max data row (since row 0 is header)
		if currentRow > maxRow {
			currentRow = maxRow // Move to last item if we deleted the last one
		}
		if currentRow > 0 {
			a.table.Select(currentRow, 0)
		}
	}

	// Ensure focus stays on table (sidebar rebuild might have stolen it)
	a.tviewApp.SetFocus(a.table)
	a.updateFooter()
}

// removeBranch is a helper to remove a branch from a slice
func removeBranch(branches []models.Branch, name string) []models.Branch {
	result := make([]models.Branch, 0, len(branches))
	for _, b := range branches {
		if b.Name != name {
			result = append(result, b)
		}
	}
	return result
}

// toggleBranchSelection toggles the selection state of the current branch
func (a *App) toggleBranchSelection() {
	row, _ := a.table.GetSelection()
	if row <= 0 || row > len(a.filteredBranches) {
		return
	}

	// Toggle selection
	a.filteredBranches[row-1].IsSelected = !a.filteredBranches[row-1].IsSelected

	// Update the checkbox in the table
	checkbox := "☐"
	if a.filteredBranches[row-1].IsSelected {
		checkbox = "☑"
	}
	a.table.GetCell(row, 0).SetText(checkbox)

	// Update footer to show selection count
	a.updateFooter()

	// Move to next row
	if row < len(a.filteredBranches) {
		a.table.Select(row+1, 0)
	}
}

// handleBulkDelete handles deletion of all selected branches
func (a *App) handleBulkDelete() {
	// Collect selected branches
	selectedBranches := make([]models.Branch, 0)
	for _, branch := range a.filteredBranches {
		if branch.IsSelected && !branch.IsProtected {
			selectedBranches = append(selectedBranches, branch)
		}
	}

	if len(selectedBranches) == 0 {
		a.ShowInfoModal("No Selection", "No branches selected for deletion.\n\nUse Space to select branches.")
		return
	}

	// Check if any protected branches were selected
	protectedCount := 0
	for _, branch := range a.filteredBranches {
		if branch.IsSelected && branch.IsProtected {
			protectedCount++
		}
	}

	if protectedCount > 0 {
		a.ShowInfoModal("Protected Branches",
			fmt.Sprintf("%d protected branch(es) were skipped.\n\nDeleting %d branch(es).",
				protectedCount, len(selectedBranches)))
	}

	// Dry-run mode
	if a.dryRun {
		branchList := ""
		for i, branch := range selectedBranches {
			if i < 10 {
				branchList += fmt.Sprintf("  • %s\n", branch.Name)
			} else {
				branchList += fmt.Sprintf("  ... and %d more\n", len(selectedBranches)-10)
				break
			}
		}
		message := fmt.Sprintf("DRY-RUN MODE:\nWould delete %d branch(es):\n\n%s\n(No actual deletion performed)",
			len(selectedBranches), branchList)
		a.ShowInfoModal("Dry Run", message)
		return
	}

	// Show bulk confirmation
	a.ShowBulkDeleteModal(selectedBranches, func() {
		// Perform bulk deletion
		successCount := 0
		failedBranches := make([]string, 0)

		for _, branch := range selectedBranches {
			// Use force delete for remote-deleted and stale branches
			force := branch.Category == models.CategoryRemoteDeleted || branch.Category == models.CategoryStale
			if err := a.gitClient.DeleteBranch(branch.Name, force); err != nil {
				failedBranches = append(failedBranches, branch.Name)
			} else {
				successCount++
				a.removeBranchFromView(branch.Name)
			}
		}

		// Show results
		if len(failedBranches) > 0 {
			message := fmt.Sprintf("Deleted %d branch(es) successfully.\n\nFailed to delete %d branch(es):\n",
				successCount, len(failedBranches))
			for i, name := range failedBranches {
				if i < 5 {
					message += fmt.Sprintf("  • %s\n", name)
				} else {
					message += fmt.Sprintf("  ... and %d more\n", len(failedBranches)-5)
					break
				}
			}
			a.ShowErrorModal("Partial Success", message)
		} else {
			a.ShowSuccessModal("Bulk Delete Complete",
				fmt.Sprintf("Successfully deleted %d branch(es).", successCount))
		}
	})
}

// sortBranches sorts the filtered branches based on current sort mode
func (a *App) sortBranches() {
	switch a.sortMode {
	case "name":
		// Sort alphabetically by name
		for i := 0; i < len(a.filteredBranches)-1; i++ {
			for j := i + 1; j < len(a.filteredBranches); j++ {
				if a.filteredBranches[i].Name > a.filteredBranches[j].Name {
					a.filteredBranches[i], a.filteredBranches[j] = a.filteredBranches[j], a.filteredBranches[i]
				}
			}
		}
	case "date":
		// Sort by date (newest first)
		for i := 0; i < len(a.filteredBranches)-1; i++ {
			for j := i + 1; j < len(a.filteredBranches); j++ {
				if a.filteredBranches[i].LastCommitDate.Before(a.filteredBranches[j].LastCommitDate) {
					a.filteredBranches[i], a.filteredBranches[j] = a.filteredBranches[j], a.filteredBranches[i]
				}
			}
		}
	case "author":
		// Sort alphabetically by author
		for i := 0; i < len(a.filteredBranches)-1; i++ {
			for j := i + 1; j < len(a.filteredBranches); j++ {
				if a.filteredBranches[i].Author > a.filteredBranches[j].Author {
					a.filteredBranches[i], a.filteredBranches[j] = a.filteredBranches[j], a.filteredBranches[i]
				}
			}
		}
	}
}

// showSearchDialog displays a search input dialog
func (a *App) showSearchDialog() {
	inputField := tview.NewInputField().
		SetLabel("Search: ").
		SetFieldWidth(40).
		SetText(a.searchFilter)

	inputField.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			a.searchFilter = inputField.GetText()
			a.pages.RemovePage("search")
			a.filterByCategory(a.currentCategory) // Re-apply filter
		} else if key == tcell.KeyEscape {
			a.pages.RemovePage("search")
		}
	})

	modal := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(inputField, 50, 0, true).
			AddItem(nil, 0, 1, false), 3, 0, true).
		AddItem(nil, 0, 1, false)

	a.pages.AddPage("search", modal, true, true)
	a.tviewApp.SetFocus(inputField)
}

// cycleSortMode cycles through sort modes
func (a *App) cycleSortMode() {
	switch a.sortMode {
	case "date":
		a.sortMode = "name"
	case "name":
		a.sortMode = "author"
	case "author":
		a.sortMode = "date"
	}

	a.ShowInfoModal("Sort Mode", fmt.Sprintf("Sorting by: %s", a.sortMode))
	a.filterByCategory(a.currentCategory) // Re-apply filter with new sort
}

// refreshScan re-scans the repository and updates the UI
func (a *App) refreshScan() {
	// Show loading message
	a.ShowInfoModal("Refreshing", "Scanning repository...")

	// Perform scan in background
	go func() {
		scanResult, err := a.scanner.Scan()
		if err != nil {
			a.tviewApp.QueueUpdateDraw(func() {
				a.ShowErrorModal("Refresh Failed", fmt.Sprintf("Failed to refresh repository:\n\n%v", err))
			})
			return
		}

		// Update UI on main thread
		a.tviewApp.QueueUpdateDraw(func() {
			a.scanResult = scanResult
			a.sidebar.UpdateCounts(
				len(scanResult.MergedBranches),
				len(scanResult.RemoteDeleted),
				len(scanResult.StaleBranches),
				len(scanResult.AllBranches),
			)
			a.filterByCategory(a.currentCategory)
			a.updateFooter() // Update footer after refresh
			a.pages.RemovePage("modal")
			a.ShowSuccessModal("Refresh Complete", "Repository scan updated successfully.")
		})
	}()
}

// showBranchDetails displays detailed information about the selected branch
func (a *App) showBranchDetails() {
	row, _ := a.table.GetSelection()
	if row <= 0 || row > len(a.filteredBranches) {
		return
	}

	branch := a.filteredBranches[row-1]

	details := fmt.Sprintf(`Branch: %s

Category: %s
Last Commit: %s
Author: %s
Protected: %v

Commit Message:
%s`,
		branch.Name,
		branch.Category.String(),
		branch.LastCommitDate.Format("2006-01-02 15:04:05"),
		branch.Author,
		branch.IsProtected,
		branch.CommitMessage)

	textView := tview.NewTextView().
		SetText(details).
		SetDynamicColors(true).
		SetScrollable(true)

	textView.SetBorder(true).
		SetTitle(" Branch Details ").
		SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyEscape || event.Rune() == 'q' {
				a.pages.RemovePage("details")
				return nil
			}
			return event
		})

	flex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(textView, 15, 0, true).
			AddItem(nil, 0, 1, false), 80, 0, true).
		AddItem(nil, 0, 1, false)

	a.pages.AddPage("details", flex, true, true)
	a.tviewApp.SetFocus(textView)
}

// updateFocusStyles updates the visual styling based on which pane has focus
func (a *App) updateFocusStyles() {
	if a.tviewApp.GetFocus() == a.sidebar {
		// Sidebar is active - bright border
		a.sidebar.SetBorderColor(tcell.ColorTeal)
		// Table is inactive - dim border and title
		a.table.SetBorderColor(tcell.ColorGray)
		a.table.SetTitleColor(tcell.ColorGray)
	} else if a.tviewApp.GetFocus() == a.table {
		// Table is active - bright border
		a.table.SetBorderColor(tcell.ColorTeal)
		a.table.SetTitleColor(tcell.ColorWhite)
		// Sidebar is inactive - dim border
		a.sidebar.SetBorderColor(tcell.ColorGray)
	}
}

// updateFooter updates the footer text based on current focus context
func (a *App) updateFooter() {
	a.updateFocusStyles()
	var footerText string

	if a.tviewApp.GetFocus() == a.sidebar {
		// Context: Sidebar (Categories)
		footerText = " Categories:\n" +
			" [↑↓] Navigate  [Enter] Select & Go to Branches  [i] Show Category Info  [Tab] Switch to Branches  [q] Quit"
	} else if a.tviewApp.GetFocus() == a.table {
		// Context: Branch Table
		selectedCount := 0
		for _, branch := range a.filteredBranches {
			if branch.IsSelected {
				selectedCount++
			}
		}

		footerText = " Branches:"
		if selectedCount > 0 {
			footerText += fmt.Sprintf(" (%d selected)", selectedCount)
		}
		footerText += "\n"
		footerText += " [↑↓] Navigate  [d] Delete  [Space] Toggle Select  [x] Delete Selected  [Enter] Details\n"
		footerText += " [/] Search  [s] Sort  [r] Refresh  [Tab] Switch to Categories  [q] Quit"
	} else {
		// Default/fallback
		footerText = " [Tab] Switch Focus  [q] Quit"
	}

	a.footer.SetText(footerText)
}

// Run starts the TUI application
func (a *App) Run() error {
	return a.tviewApp.Run()
}
