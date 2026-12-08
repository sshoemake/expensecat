package cli

import (
	"expensecat/internal/storage"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	CategorizePreview = iota
	CategorizeConfirmApply
	CategorizeManualGroups
	CategorizeManualCategory
)

const maxPreviewSuggestions = 10

var categorizeLogo = ` /\_/\  
( $.$ )  
(  >🏷️ )  %s`

type CategorizeModel struct {
	storage        storage.Storage
	plan           storage.CategorizationPlan
	categories     []string
	mode           int
	groupCursor    int
	categoryCursor int
	errorMsg       string
	successMsg     string
	quitting       bool
}

func NewCategorizeModel(store storage.Storage) CategorizeModel {
	m := CategorizeModel{
		storage: store,
		mode:    CategorizePreview,
	}
	m.loadCategories()
	m.loadPlan()
	return m
}

func (m *CategorizeModel) loadCategories() {
	m.categories = nil
	categories, err := m.storage.GetCategories()
	if err != nil {
		m.errorMsg = fmt.Sprintf("Failed to load categories: %v", err)
		return
	}
	for _, category := range categories {
		if storage.IsUncategorized(category) {
			continue
		}
		m.categories = append(m.categories, category)
	}
}

func (m *CategorizeModel) loadPlan() {
	m.plan = storage.CategorizationPlan{}

	expenses, err := m.storage.GetAllExpenses(nil, nil)
	if err != nil {
		m.errorMsg = fmt.Sprintf("Failed to load expenses: %v", err)
		return
	}
	recurring, err := m.storage.GetRecurringExpenses()
	if err != nil {
		m.errorMsg = fmt.Sprintf("Failed to load recurring expenses: %v", err)
		return
	}

	m.plan = storage.BuildCategorizationPlan(expenses, recurring)
	m.clampCursor()
}

func (m *CategorizeModel) clampCursor() {
	if m.groupCursor >= len(m.plan.Groups) {
		m.groupCursor = len(m.plan.Groups) - 1
	}
	if m.groupCursor < 0 {
		m.groupCursor = 0
	}
	if m.categoryCursor >= len(m.categories) {
		m.categoryCursor = len(m.categories) - 1
	}
	if m.categoryCursor < 0 {
		m.categoryCursor = 0
	}
}

func (m CategorizeModel) Init() tea.Cmd {
	return nil
}

func (m CategorizeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch m.mode {
	case CategorizePreview:
		return m.updatePreview(keyMsg)
	case CategorizeConfirmApply:
		return m.updateConfirmApply(keyMsg)
	case CategorizeManualGroups:
		return m.updateManualGroups(keyMsg)
	case CategorizeManualCategory:
		return m.updateManualCategory(keyMsg)
	}
	return m, nil
}

func (m CategorizeModel) updatePreview(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		return m, func() tea.Msg {
			return NavigationMsg{Destination: ScreenMainMenu}
		}
	case "a":
		if len(m.plan.Suggestions) == 0 {
			m.errorMsg = "No automatic suggestions to apply"
			m.successMsg = ""
			return m, nil
		}
		m.mode = CategorizeConfirmApply
		m.errorMsg = ""
		m.successMsg = ""
	case "m":
		m.mode = CategorizeManualGroups
		m.errorMsg = ""
		m.successMsg = ""
		m.clampCursor()
	case "r":
		m.errorMsg = ""
		m.successMsg = ""
		m.loadPlan()
		if m.errorMsg == "" {
			m.successMsg = "Expenses rescanned"
		}
	}
	return m, nil
}

func (m CategorizeModel) updateConfirmApply(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc", "n", "N":
		m.mode = CategorizePreview
	case "y", "Y", "enter":
		m.applySuggestions()
		m.mode = CategorizePreview
	}
	return m, nil
}

func (m CategorizeModel) updateManualGroups(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		m.mode = CategorizePreview
		m.errorMsg = ""
		m.successMsg = ""
	case "up", "k":
		if m.groupCursor > 0 {
			m.groupCursor--
		}
	case "down", "j":
		if m.groupCursor < len(m.plan.Groups)-1 {
			m.groupCursor++
		}
	case "enter":
		if len(m.plan.Groups) == 0 {
			return m, nil
		}
		if len(m.categories) == 0 {
			m.errorMsg = "No categories configured. Add one in Settings first."
			return m, nil
		}
		m.mode = CategorizeManualCategory
		m.categoryCursor = 0
		m.errorMsg = ""
		m.successMsg = ""
	}
	return m, nil
}

func (m CategorizeModel) updateManualCategory(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		m.mode = CategorizeManualGroups
	case "up", "k":
		if m.categoryCursor > 0 {
			m.categoryCursor--
		} else {
			m.categoryCursor = len(m.categories) - 1
		}
	case "down", "j":
		if m.categoryCursor < len(m.categories)-1 {
			m.categoryCursor++
		} else {
			m.categoryCursor = 0
		}
	case "enter":
		if m.groupCursor < len(m.plan.Groups) && m.categoryCursor < len(m.categories) {
			m.applyCategoryToGroup(m.plan.Groups[m.groupCursor], m.categories[m.categoryCursor])
			m.mode = CategorizeManualGroups
		}
	}
	return m, nil
}

func (m *CategorizeModel) applySuggestions() {
	suggestions := append([]storage.CategorySuggestion(nil), m.plan.Suggestions...)
	applied := 0
	var failures []string

	for _, suggestion := range suggestions {
		expense, err := m.storage.GetExpense(suggestion.ExpenseID)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", suggestion.ExpenseName, err))
			continue
		}
		expense.Category = suggestion.Category
		if err := m.storage.UpdateExpense(expense.ID, expense); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", suggestion.ExpenseName, err))
			continue
		}
		applied++
	}

	m.loadPlan()
	m.successMsg = ""
	m.errorMsg = ""
	if applied > 0 {
		m.successMsg = fmt.Sprintf("Updated %d of %d suggested expenses", applied, len(suggestions))
	}
	if len(failures) > 0 {
		m.errorMsg = fmt.Sprintf("Failed to update %d expenses: %s", len(failures), failures[0])
	}
}

func (m *CategorizeModel) applyCategoryToGroup(group storage.UncategorizedGroup, category string) {
	applied := 0
	var failures []string

	for _, id := range group.ExpenseIDs {
		expense, err := m.storage.GetExpense(id)
		if err != nil {
			failures = append(failures, err.Error())
			continue
		}
		expense.Category = category
		if err := m.storage.UpdateExpense(expense.ID, expense); err != nil {
			failures = append(failures, err.Error())
			continue
		}
		applied++
	}

	m.loadPlan()
	m.successMsg = ""
	m.errorMsg = ""
	if applied > 0 {
		m.successMsg = fmt.Sprintf("Updated %d expenses in %q to %s", applied, group.Name, category)
	}
	if len(failures) > 0 {
		m.errorMsg = fmt.Sprintf("Failed to update %d expenses: %s", len(failures), failures[0])
	}
}

func (m CategorizeModel) View() string {
	switch m.mode {
	case CategorizeConfirmApply:
		return m.viewConfirmApply()
	case CategorizeManualGroups:
		return m.viewManualGroups()
	case CategorizeManualCategory:
		return m.viewManualCategory()
	default:
		return m.viewPreview()
	}
}

func (m CategorizeModel) viewPreview() string {
	var s strings.Builder

	s.WriteString(renderLogo(categorizeLogo) + "\n\n")
	s.WriteString("Categorize Expenses\n")
	s.WriteString("───────────────────────────────────────\n\n")

	m.writeMessages(&s)

	recurringCount, likeCount := 0, 0
	for _, suggestion := range m.plan.Suggestions {
		if suggestion.Source == storage.SuggestionSourceRecurring {
			recurringCount++
		} else {
			likeCount++
		}
	}

	fmt.Fprintf(&s, "Scanned %d uncategorized expenses\n", m.plan.Scanned)
	fmt.Fprintf(&s, "  Recurring matches:    %d\n", recurringCount)
	fmt.Fprintf(&s, "  Like-expense matches: %d\n", likeCount)
	fmt.Fprintf(&s, "  Unique names left:    %d\n\n", len(m.plan.Groups))

	if len(m.plan.Suggestions) == 0 {
		s.WriteString("No automatic suggestions found.\n")
	} else {
		s.WriteString("Proposed changes:\n")
		for i, suggestion := range m.plan.Suggestions {
			if i >= maxPreviewSuggestions {
				fmt.Fprintf(&s, "  ... and %d more\n", len(m.plan.Suggestions)-maxPreviewSuggestions)
				break
			}
			fmt.Fprintf(&s, "  [%s] %-24s -> %s\n",
				suggestion.Source, trunc(suggestion.ExpenseName, 24), suggestion.Category)
			if suggestion.Detail != "" {
				fmt.Fprintf(&s, "        matched %q\n", suggestion.Detail)
			}
		}
	}

	s.WriteString("\n───────────────────────────────────────\n")
	if len(m.plan.Suggestions) > 0 {
		fmt.Fprintf(&s, "a Apply %d suggestions   ", len(m.plan.Suggestions))
	}
	s.WriteString("m Manual groups\n")
	s.WriteString("r Rescan                 esc Back\n")

	return s.String()
}

func (m CategorizeModel) viewConfirmApply() string {
	var s strings.Builder

	s.WriteString(renderLogo(categorizeLogo) + "\n\n")
	s.WriteString("Apply Suggestions?\n")
	s.WriteString("───────────────────────────────────────\n\n")

	fmt.Fprintf(&s, "This will update %d uncategorized expenses.\n", len(m.plan.Suggestions))
	s.WriteString("Only the category field will change.\n\n")
	s.WriteString("y Apply   n Cancel\n")

	return s.String()
}

func (m CategorizeModel) viewManualGroups() string {
	var s strings.Builder

	s.WriteString(renderLogo(categorizeLogo) + "\n\n")
	s.WriteString("Categorize Expenses — Manual Groups\n")
	s.WriteString("───────────────────────────────────────\n\n")

	m.writeMessages(&s)

	if len(m.plan.Groups) == 0 {
		s.WriteString("No uncategorized expenses remain.\n")
		s.WriteString("\n───────────────────────────────────────\n")
		s.WriteString("esc Back\n")
		return s.String()
	}

	fmt.Fprintf(&s, "Uncategorized groups (%d), most records first:\n\n", len(m.plan.Groups))
	for i, group := range m.plan.Groups {
		cursor := "  "
		if m.groupCursor == i {
			cursor = "> "
		}
		fmt.Fprintf(&s, "%s%-28s %3d records %10.2f\n",
			cursor, trunc(group.Name, 28), group.Count, group.Total)
	}

	s.WriteString("\n───────────────────────────────────────\n")
	s.WriteString("↑↓ Select   Enter Assign category   esc Back\n")

	return s.String()
}

func (m CategorizeModel) viewManualCategory() string {
	var s strings.Builder

	s.WriteString(renderLogo(categorizeLogo) + "\n\n")
	s.WriteString("Assign Category\n")
	s.WriteString("───────────────────────────────────────\n\n")

	if m.groupCursor < len(m.plan.Groups) {
		group := m.plan.Groups[m.groupCursor]
		fmt.Fprintf(&s, "Group: %s (%d records, %.2f)\n\n", group.Name, group.Count, group.Total)
	}
	s.WriteString("Choose a category:\n\n")

	for i, category := range m.categories {
		cursor := "  "
		if m.categoryCursor == i {
			cursor = "> "
		}
		fmt.Fprintf(&s, "%s%s\n", cursor, category)
	}

	s.WriteString("\n───────────────────────────────────────\n")
	s.WriteString("↑↓ Select   Enter Assign   esc Cancel\n")

	return s.String()
}

func (m CategorizeModel) writeMessages(s *strings.Builder) {
	if m.successMsg != "" {
		s.WriteString("\x1b[32m")
		s.WriteString(m.successMsg)
		s.WriteString("\x1b[0m\n\n")
	}
	if m.errorMsg != "" {
		s.WriteString("\x1b[31m")
		s.WriteString(m.errorMsg)
		s.WriteString("\x1b[0m\n\n")
	}
}

func (m CategorizeModel) IsQuitting() bool {
	return m.quitting
}
