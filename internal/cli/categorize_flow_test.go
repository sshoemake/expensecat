package cli

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"expensecat/internal/storage"

	tea "github.com/charmbracelet/bubbletea"
)

type mockCategorizeStore struct {
	expenses      []storage.Expense
	recurring     []storage.RecurringExpense
	categories    []string
	categoriesErr error
	expensesErr   error
	recurringErr  error
	getExpenseErr error
	updateErr     error
	updatedIDs    []string
}

func (m *mockCategorizeStore) Close() error                        { return nil }
func (m *mockCategorizeStore) GetConfig() (*storage.Config, error) { return &storage.Config{}, nil }
func (m *mockCategorizeStore) GetCategories() ([]string, error) {
	return append([]string(nil), m.categories...), m.categoriesErr
}
func (m *mockCategorizeStore) UpdateCategories([]string) error     { return nil }
func (m *mockCategorizeStore) GetCurrency() (string, error)        { return "usd", nil }
func (m *mockCategorizeStore) UpdateCurrency(string) error         { return nil }
func (m *mockCategorizeStore) GetStartDate() (int, error)          { return 1, nil }
func (m *mockCategorizeStore) UpdateStartDate(int) error           { return nil }
func (m *mockCategorizeStore) GetExclusionList() ([]string, error) { return nil, nil }
func (m *mockCategorizeStore) AddExclusion(string) error           { return nil }
func (m *mockCategorizeStore) RemoveExclusion(string) error        { return nil }
func (m *mockCategorizeStore) UpdateExclusionList([]string) error  { return nil }
func (m *mockCategorizeStore) GetImportPath() (string, error)      { return "", nil }
func (m *mockCategorizeStore) UpdateImportPath(string) error       { return nil }
func (m *mockCategorizeStore) GetRecurringExpenses() ([]storage.RecurringExpense, error) {
	return append([]storage.RecurringExpense(nil), m.recurring...), m.recurringErr
}
func (m *mockCategorizeStore) GetRecurringExpense(string) (storage.RecurringExpense, error) {
	return storage.RecurringExpense{}, fmt.Errorf("not found")
}
func (m *mockCategorizeStore) AddRecurringExpense(storage.RecurringExpense) error { return nil }
func (m *mockCategorizeStore) RemoveRecurringExpense(string, bool) error          { return nil }
func (m *mockCategorizeStore) UpdateRecurringExpense(string, storage.RecurringExpense, bool) error {
	return nil
}
func (m *mockCategorizeStore) GetAllExpenses(startDate, endDate *time.Time) ([]storage.Expense, error) {
	if m.expensesErr != nil {
		return nil, m.expensesErr
	}
	result := make([]storage.Expense, 0, len(m.expenses))
	for _, exp := range m.expenses {
		if startDate != nil && exp.Date.Before(*startDate) {
			continue
		}
		if endDate != nil && exp.Date.After(*endDate) {
			continue
		}
		result = append(result, exp)
	}
	return result, nil
}
func (m *mockCategorizeStore) GetExpense(id string) (storage.Expense, error) {
	if m.getExpenseErr != nil {
		return storage.Expense{}, m.getExpenseErr
	}
	for _, exp := range m.expenses {
		if exp.ID == id {
			return exp, nil
		}
	}
	return storage.Expense{}, fmt.Errorf("expense with ID %s not found", id)
}
func (m *mockCategorizeStore) AddExpense(storage.Expense) error            { return nil }
func (m *mockCategorizeStore) RemoveExpense(string) error                  { return nil }
func (m *mockCategorizeStore) AddMultipleExpenses([]storage.Expense) error { return nil }
func (m *mockCategorizeStore) RemoveMultipleExpenses([]string) error       { return nil }
func (m *mockCategorizeStore) UpdateExpense(id string, expense storage.Expense) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	for i := range m.expenses {
		if m.expenses[i].ID == id {
			m.expenses[i] = expense
			m.expenses[i].ID = id
			m.updatedIDs = append(m.updatedIDs, id)
			return nil
		}
	}
	return fmt.Errorf("expense with ID %s not found", id)
}

func categorizeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func newCategorizeTestStore() *mockCategorizeStore {
	date := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	return &mockCategorizeStore{
		categories: []string{"Food", "Travel", "Uncategorized"},
		expenses: []storage.Expense{
			{ID: "uncat", Name: "Netflix Subscription", Category: "", Amount: 15.99, Date: date},
			{ID: "cat", Name: "Netflix Subscription", Category: "Food", Amount: 15.99, Date: date},
		},
		recurring: []storage.RecurringExpense{
			{ID: "rec-1", Name: "Netflix", Category: "Entertainment"},
		},
	}
}

func TestNewCategorizeModel_LoadsPlanAndCategories(t *testing.T) {
	store := newCategorizeTestStore()

	model := NewCategorizeModel(store)

	if model.mode != CategorizePreview {
		t.Errorf("mode = %d, want %d", model.mode, CategorizePreview)
	}
	if model.plan.Scanned != 1 {
		t.Errorf("Scanned = %d, want 1", model.plan.Scanned)
	}
	if len(model.plan.Suggestions) != 1 {
		t.Fatalf("len(Suggestions) = %d, want 1", len(model.plan.Suggestions))
	}
	if model.plan.Suggestions[0].Category != "Entertainment" {
		t.Errorf("suggested category = %q, want Entertainment", model.plan.Suggestions[0].Category)
	}
	if len(model.categories) != 2 || model.categories[0] != "Food" || model.categories[1] != "Travel" {
		t.Errorf("categories = %v, want [Food Travel]", model.categories)
	}
}

func TestCategorizeModel_ApplySuggestions(t *testing.T) {
	store := newCategorizeTestStore()
	model := NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('a'))
	model = updated.(CategorizeModel)
	if model.mode != CategorizeConfirmApply {
		t.Fatalf("mode = %d, want %d", model.mode, CategorizeConfirmApply)
	}

	updated, _ = model.Update(categorizeKey('y'))
	model = updated.(CategorizeModel)

	if model.mode != CategorizePreview {
		t.Errorf("mode = %d, want %d", model.mode, CategorizePreview)
	}
	if len(store.updatedIDs) != 1 || store.updatedIDs[0] != "uncat" {
		t.Errorf("updatedIDs = %v, want [uncat]", store.updatedIDs)
	}
	saved, err := store.GetExpense("uncat")
	if err != nil {
		t.Fatalf("GetExpense() error = %v", err)
	}
	if saved.Category != "Entertainment" {
		t.Errorf("saved category = %q, want Entertainment", saved.Category)
	}
	if model.plan.Scanned != 0 {
		t.Errorf("Scanned after apply = %d, want 0", model.plan.Scanned)
	}
	if !strings.Contains(model.successMsg, "Updated 1 of 1") {
		t.Errorf("successMsg = %q, want update summary", model.successMsg)
	}
}

func TestCategorizeModel_ApplySuggestions_Cancel(t *testing.T) {
	store := newCategorizeTestStore()
	model := NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('a'))
	model = updated.(CategorizeModel)
	updated, _ = model.Update(categorizeKey('n'))
	model = updated.(CategorizeModel)

	if model.mode != CategorizePreview {
		t.Errorf("mode = %d, want %d", model.mode, CategorizePreview)
	}
	if len(store.updatedIDs) != 0 {
		t.Errorf("updatedIDs = %v, want none", store.updatedIDs)
	}
}

func TestCategorizeModel_ApplySuggestions_NoSuggestions(t *testing.T) {
	store := &mockCategorizeStore{categories: []string{"Food"}}
	model := NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('a'))
	model = updated.(CategorizeModel)

	if model.mode != CategorizePreview {
		t.Errorf("mode = %d, want %d", model.mode, CategorizePreview)
	}
	if !strings.Contains(model.errorMsg, "No automatic suggestions") {
		t.Errorf("errorMsg = %q, want no-suggestions message", model.errorMsg)
	}
}

func TestCategorizeModel_ManualGroupAssignment(t *testing.T) {
	date := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	store := &mockCategorizeStore{
		categories: []string{"Food", "Travel"},
		expenses: []storage.Expense{
			{ID: "u1", Name: "Coffee Shop", Category: "", Amount: 5, Date: date},
			{ID: "u2", Name: "Coffee Shop", Category: "", Amount: 6, Date: date},
			{ID: "u3", Name: "Other", Category: "", Amount: 7, Date: date},
		},
	}
	model := NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('m'))
	model = updated.(CategorizeModel)
	if model.mode != CategorizeManualGroups {
		t.Fatalf("mode = %d, want %d", model.mode, CategorizeManualGroups)
	}
	if len(model.plan.Groups) != 2 || model.plan.Groups[0].Name != "Coffee Shop" {
		t.Fatalf("groups = %+v, want Coffee Shop first", model.plan.Groups)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(CategorizeModel)
	if model.mode != CategorizeManualCategory {
		t.Fatalf("mode = %d, want %d", model.mode, CategorizeManualCategory)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(CategorizeModel)

	if len(store.updatedIDs) != 2 {
		t.Fatalf("updatedIDs = %v, want 2 IDs", store.updatedIDs)
	}
	for _, id := range []string{"u1", "u2"} {
		saved, err := store.GetExpense(id)
		if err != nil {
			t.Fatalf("GetExpense(%q) error = %v", id, err)
		}
		if saved.Category != "Food" {
			t.Errorf("%s category = %q, want Food", id, saved.Category)
		}
	}
	if len(model.plan.Groups) != 1 || model.plan.Groups[0].Name != "Other" {
		t.Errorf("groups after apply = %+v, want only Other", model.plan.Groups)
	}
	if !strings.Contains(model.successMsg, "Updated 2 expenses") {
		t.Errorf("successMsg = %q, want update summary", model.successMsg)
	}
}

func TestCategorizeModel_ManualGroups_NoCategories(t *testing.T) {
	store := &mockCategorizeStore{
		expenses: []storage.Expense{
			{ID: "u1", Name: "Coffee Shop", Category: "", Amount: 5, Date: time.Now()},
		},
	}
	model := NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('m'))
	model = updated.(CategorizeModel)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(CategorizeModel)

	if model.mode != CategorizeManualGroups {
		t.Errorf("mode = %d, want %d", model.mode, CategorizeManualGroups)
	}
	if !strings.Contains(model.errorMsg, "No categories configured") {
		t.Errorf("errorMsg = %q, want no-categories message", model.errorMsg)
	}
}

func TestCategorizeModel_EscNavigation(t *testing.T) {
	store := &mockCategorizeStore{
		categories: []string{"Food"},
		expenses: []storage.Expense{
			{ID: "u1", Name: "Coffee Shop", Category: "", Amount: 5, Date: time.Now()},
		},
	}
	model := NewCategorizeModel(store)

	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("Esc from preview should return navigation command")
	}
	msg, ok := cmd().(NavigationMsg)
	if !ok || msg.Destination != ScreenMainMenu {
		t.Errorf("Esc destination = %v, want ScreenMainMenu", msg)
	}

	updated, _ := model.Update(categorizeKey('m'))
	model = updated.(CategorizeModel)
	if model.mode != CategorizeManualGroups {
		t.Fatalf("mode = %d, want %d", model.mode, CategorizeManualGroups)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(CategorizeModel)
	if model.mode != CategorizePreview {
		t.Errorf("mode after Esc = %d, want %d", model.mode, CategorizePreview)
	}
}

func TestCategorizeModel_Rescan(t *testing.T) {
	store := &mockCategorizeStore{categories: []string{"Food"}}
	model := NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('r'))
	model = updated.(CategorizeModel)

	if model.successMsg != "Expenses rescanned" {
		t.Errorf("successMsg = %q, want rescan message", model.successMsg)
	}
}

func TestCategorizeModel_ApplySuggestions_ReportsFailures(t *testing.T) {
	store := newCategorizeTestStore()
	store.updateErr = fmt.Errorf("disk full")
	model := NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('a'))
	model = updated.(CategorizeModel)
	updated, _ = model.Update(categorizeKey('y'))
	model = updated.(CategorizeModel)

	if !strings.Contains(model.errorMsg, "Failed to update 1 expenses") {
		t.Errorf("errorMsg = %q, want failure summary", model.errorMsg)
	}
	if model.successMsg != "" {
		t.Errorf("successMsg = %q, want empty", model.successMsg)
	}
}

func TestCategorizeModel_View(t *testing.T) {
	store := newCategorizeTestStore()
	model := NewCategorizeModel(store)

	preview := model.View()
	for _, want := range []string{"Categorize Expenses", "Scanned 1 uncategorized", "Proposed changes", "Netflix"} {
		if !strings.Contains(preview, want) {
			t.Errorf("preview view missing %q", want)
		}
	}

	model.mode = CategorizeConfirmApply
	confirm := model.View()
	if !strings.Contains(confirm, "Apply Suggestions?") {
		t.Error("confirm view missing Apply Suggestions?")
	}

	model.mode = CategorizeManualGroups
	manual := model.View()
	if !strings.Contains(manual, "Manual Groups") {
		t.Error("manual view missing Manual Groups")
	}

	model.mode = CategorizeManualCategory
	picker := model.View()
	if !strings.Contains(picker, "Assign Category") || !strings.Contains(picker, "Food") {
		t.Error("category view missing Assign Category or categories")
	}
}

func TestMainMenuModel_EnterOnCategorize(t *testing.T) {
	model := NewMainMenuModel()
	model.cursor = MenuCategorize

	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on Categorize Expenses should return command")
	}
	msg, ok := cmd().(NavigationMsg)
	if !ok || msg.Destination != ScreenCategorize {
		t.Errorf("destination = %v, want ScreenCategorize", msg)
	}
}

func TestAppModel_NavigationToCategorize(t *testing.T) {
	store := newCategorizeTestStore()
	model := NewAppModel(store)

	updated, _ := model.Update(NavigationMsg{Destination: ScreenCategorize})
	model = updated.(AppModel)

	if model.currentScreen != ScreenCategorize {
		t.Errorf("currentScreen = %d, want %d", model.currentScreen, ScreenCategorize)
	}
	if view := model.View(); !strings.Contains(view, "Categorize Expenses") {
		t.Error("Categorize view not rendered")
	}
}

func TestCategorizeModel_Init(t *testing.T) {
	model := NewCategorizeModel(&mockCategorizeStore{})

	if cmd := model.Init(); cmd != nil {
		t.Error("Init() should return nil")
	}
}

func TestCategorizeModel_CtrlCQuits(t *testing.T) {
	for _, mode := range []int{
		CategorizePreview,
		CategorizeConfirmApply,
		CategorizeManualGroups,
		CategorizeManualCategory,
	} {
		model := NewCategorizeModel(&mockCategorizeStore{})
		model.mode = mode

		updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		model = updated.(CategorizeModel)

		if !model.IsQuitting() {
			t.Errorf("mode %d: IsQuitting() = false, want true", mode)
		}
		if cmd == nil {
			t.Errorf("mode %d: Ctrl+C should return quit command", mode)
		}
	}
}

func TestCategorizeModel_ManualCategoryNavigation(t *testing.T) {
	store := &mockCategorizeStore{
		categories: []string{"Food", "Travel"},
		expenses: []storage.Expense{
			{ID: "u1", Name: "Coffee Shop", Category: "", Amount: 5, Date: time.Now()},
		},
	}
	model := NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('m'))
	model = updated.(CategorizeModel)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(CategorizeModel)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(CategorizeModel)
	if model.categoryCursor != 1 {
		t.Errorf("categoryCursor after down = %d, want 1", model.categoryCursor)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(CategorizeModel)
	if model.categoryCursor != 0 {
		t.Errorf("categoryCursor after wrap down = %d, want 0", model.categoryCursor)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(CategorizeModel)
	if model.categoryCursor != 1 {
		t.Errorf("categoryCursor after wrap up = %d, want 1", model.categoryCursor)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(CategorizeModel)
	if model.mode != CategorizeManualGroups {
		t.Errorf("mode after Esc = %d, want %d", model.mode, CategorizeManualGroups)
	}
}

func TestCategorizeModel_ManualGroupApplyFailure(t *testing.T) {
	store := &mockCategorizeStore{
		categories: []string{"Food"},
		expenses: []storage.Expense{
			{ID: "u1", Name: "Coffee Shop", Category: "", Amount: 5, Date: time.Now()},
		},
	}
	model := NewCategorizeModel(store)
	store.updateErr = fmt.Errorf("disk full")

	updated, _ := model.Update(categorizeKey('m'))
	model = updated.(CategorizeModel)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(CategorizeModel)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(CategorizeModel)

	if !strings.Contains(model.errorMsg, "Failed to update 1 expenses") {
		t.Errorf("errorMsg = %q, want failure summary", model.errorMsg)
	}
	if model.successMsg != "" {
		t.Errorf("successMsg = %q, want empty", model.successMsg)
	}
}

func TestCategorizeModel_ViewShowsMessages(t *testing.T) {
	model := NewCategorizeModel(&mockCategorizeStore{})
	model.successMsg = "Changes saved"
	model.errorMsg = "Something failed"

	view := model.View()
	if !strings.Contains(view, "Changes saved") {
		t.Error("View() should contain success message")
	}
	if !strings.Contains(view, "Something failed") {
		t.Error("View() should contain error message")
	}
}

func TestCategorizeModel_LoadErrors(t *testing.T) {
	tests := []struct {
		name  string
		store *mockCategorizeStore
		want  string
	}{
		{
			name:  "categories",
			store: &mockCategorizeStore{categoriesErr: fmt.Errorf("boom")},
			want:  "Failed to load categories",
		},
		{
			name:  "expenses",
			store: &mockCategorizeStore{categories: []string{"Food"}, expensesErr: fmt.Errorf("boom")},
			want:  "Failed to load expenses",
		},
		{
			name:  "recurring",
			store: &mockCategorizeStore{categories: []string{"Food"}, recurringErr: fmt.Errorf("boom")},
			want:  "Failed to load recurring expenses",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := NewCategorizeModel(tt.store)
			if !strings.Contains(model.errorMsg, tt.want) {
				t.Errorf("errorMsg = %q, want %q", model.errorMsg, tt.want)
			}
		})
	}
}

func TestAppModel_Update_KeyMsg_Categorize(t *testing.T) {
	store := newCategorizeTestStore()
	model := NewAppModel(store)
	model.currentScreen = ScreenCategorize
	model.categorizeModel = NewCategorizeModel(store)

	updated, _ := model.Update(categorizeKey('m'))
	model = updated.(AppModel)

	if model.categorizeModel.mode != CategorizeManualGroups {
		t.Errorf("categorize mode = %d, want %d", model.categorizeModel.mode, CategorizeManualGroups)
	}
}
