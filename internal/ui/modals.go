package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/hadfielj/git-cleanup-buddy/internal/models"
	"github.com/rivo/tview"
)

// closeModal removes the modal and restores focus to the previous pane
func (a *App) closeModal() {
	a.modalDepth--

	// Only restore focus when all modals are closed
	if a.modalDepth == 0 && a.previousFocus != nil {
		savedFocus := a.previousFocus
		a.previousFocus = nil // Clear first to avoid issues

		// Remove the modal page
		a.pages.RemovePage("modal")
		a.pages.SwitchToPage("main")

		// Set focus on mainFlex first (which is the focusable container)
		// This ensures the flex receives input and can delegate to children
		a.tviewApp.SetFocus(a.mainFlex)

		// Queue an update to set focus on the actual target primitive
		a.tviewApp.QueueUpdateDraw(func() {
			// Now focus the saved element (table or sidebar)
			a.tviewApp.SetFocus(savedFocus)
			a.updateFooter()
		})
	} else {
		a.pages.RemovePage("modal")
	}
}

// ShowConfirmationModal displays a confirmation dialog
func (a *App) ShowConfirmationModal(title, message string, onConfirm func()) {
	// Save current focus only for first modal in chain (if not already set)
	if a.modalDepth == 0 && a.previousFocus == nil {
		a.previousFocus = a.tviewApp.GetFocus()
	}
	a.modalDepth++

	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"Yes", "No"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			// Call callback first, then close modal
			// This ensures nested modals (like success) don't save wrong focus
			if buttonLabel == "Yes" && onConfirm != nil {
				onConfirm()
			}
			a.closeModal()
		})

	modal.SetTitle(title).SetBorder(true)
	modal.SetBackgroundColor(tcell.ColorDefault)

	// Add input capture for Enter/Escape
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Rune() == 'q' || event.Rune() == 'Q' {
			a.closeModal()
			return nil
		}
		return event
	})

	a.pages.AddPage("modal", modal, true, true)
}

// ShowErrorModal displays an error message
func (a *App) ShowErrorModal(title, message string) {
	// Save current focus only for first modal in chain
	if a.modalDepth == 0 {
		a.previousFocus = a.tviewApp.GetFocus()
	}
	a.modalDepth++

	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.closeModal()
		})

	modal.SetTitle(title).SetBorder(true)
	modal.SetBackgroundColor(tcell.ColorDefault)
	modal.SetTextColor(tcell.ColorRed)

	// Add input capture for Enter/Escape
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter || event.Key() == tcell.KeyEscape || event.Rune() == 'q' || event.Rune() == 'Q' {
			a.closeModal()
			return nil
		}
		return event
	})

	a.pages.AddPage("modal", modal, true, true)
}

// ShowSuccessModal displays a success message
func (a *App) ShowSuccessModal(title, message string) {
	// Save current focus only for first modal in chain
	if a.modalDepth == 0 {
		a.previousFocus = a.tviewApp.GetFocus()
	}
	a.modalDepth++

	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.closeModal()
		})

	modal.SetTitle(title).SetBorder(true)
	modal.SetBackgroundColor(tcell.ColorDefault)
	modal.SetTextColor(tcell.ColorGreen)

	// Add input capture for Enter/Escape
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter || event.Key() == tcell.KeyEscape || event.Rune() == 'q' || event.Rune() == 'Q' {
			a.closeModal()
			return nil
		}
		return event
	})

	a.pages.AddPage("modal", modal, true, true)
}

// ShowInfoModal displays an informational message
func (a *App) ShowInfoModal(title, message string) {
	// Save current focus only for first modal in chain
	if a.modalDepth == 0 {
		a.previousFocus = a.tviewApp.GetFocus()
	}
	a.modalDepth++

	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.closeModal()
		})

	modal.SetTitle(title).SetBorder(true)
	modal.SetBackgroundColor(tcell.ColorDefault)

	// Add input capture for Enter/Escape
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter || event.Key() == tcell.KeyEscape || event.Rune() == 'q' || event.Rune() == 'Q' {
			a.closeModal()
			return nil
		}
		return event
	})

	a.pages.AddPage("modal", modal, true, true)
}

// ShowBulkDeleteModal displays a confirmation dialog for bulk deletion
func (a *App) ShowBulkDeleteModal(branches []models.Branch, onConfirm func()) {
	// Save current focus only for first modal in chain
	if a.modalDepth == 0 {
		a.previousFocus = a.tviewApp.GetFocus()
	}
	a.modalDepth++

	branchList := ""
	for i, branch := range branches {
		if i < 10 { // Show first 10
			branchList += fmt.Sprintf("  • %s\n", branch.Name)
		} else {
			branchList += fmt.Sprintf("  ... and %d more\n", len(branches)-10)
			break
		}
	}

	message := fmt.Sprintf("Delete %d branch(es)?\n\n%s", len(branches), branchList)

	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"Delete All", "Cancel"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			// Call callback first, then close modal
			// This ensures nested modals don't save wrong focus
			if buttonLabel == "Delete All" && onConfirm != nil {
				onConfirm()
			}
			a.closeModal()
		})

	modal.SetTitle(" Confirm Bulk Delete ").SetBorder(true)
	modal.SetBackgroundColor(tcell.ColorDefault)

	// Add input capture for Escape/q to cancel
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Rune() == 'q' || event.Rune() == 'Q' {
			a.closeModal()
			return nil
		}
		return event
	})

	a.pages.AddPage("modal", modal, true, true)
}

// ShowDryRunModal displays information about what would be deleted in dry-run mode
func (a *App) ShowDryRunModal(branchName string) {
	// Save current focus only for first modal in chain
	if a.modalDepth == 0 {
		a.previousFocus = a.tviewApp.GetFocus()
	}
	a.modalDepth++

	message := fmt.Sprintf("DRY-RUN MODE:\nWould delete branch: %s\n\n(No actual deletion performed)", branchName)

	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.closeModal()
		})

	modal.SetTitle(" Dry Run ").SetBorder(true)
	modal.SetBackgroundColor(tcell.ColorDefault)
	modal.SetTextColor(tcell.ColorYellow)

	// Add input capture for Enter/Escape
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter || event.Key() == tcell.KeyEscape || event.Rune() == 'q' || event.Rune() == 'Q' {
			a.closeModal()
			return nil
		}
		return event
	})

	a.pages.AddPage("modal", modal, true, true)
}
