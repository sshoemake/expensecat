package cli

import (
	"expensecat/internal/storage"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func pasteMsg(text string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: true}
}

func TestApplyTextEdit_PasteIgnoresStringBrackets(t *testing.T) {
	msg := pasteMsg("clipboard text")

	// Bubble Tea deliberately wraps pasted text in brackets for String() so
	// that paste content cannot trigger keybindings.
	if msg.String() != "[clipboard text]" {
		t.Fatalf("KeyMsg.String() = %q, want bracketed paste marker", msg.String())
	}

	value, tail, handled := applyTextEdit(msg, "", 0)
	if !handled {
		t.Fatal("paste should be handled")
	}
	if value != "clipboard text" {
		t.Errorf("value = %q, want %q", value, "clipboard text")
	}
	if tail != 0 {
		t.Errorf("tail = %d, want 0", tail)
	}
}

func TestApplyTextEdit_NormalizesPastedWhitespace(t *testing.T) {
	value, _, _ := applyTextEdit(pasteMsg("one\ntwo\tthree\r\nfour"), "", 0)
	want := "one two three  four"
	if value != want {
		t.Errorf("value = %q, want %q", value, want)
	}
}

func TestApplyTextEdit_CursorMovementAndEditing(t *testing.T) {
	value, tail, handled := applyTextEdit(tea.KeyMsg{Type: tea.KeyLeft}, "abcd", 0)
	if !handled || value != "abcd" || tail != 1 {
		t.Fatalf("left: value=%q tail=%d handled=%v", value, tail, handled)
	}

	value, tail, _ = applyTextEdit(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("X")}, value, tail)
	if value != "abcXd" || tail != 1 {
		t.Fatalf("insert: value=%q tail=%d", value, tail)
	}

	value, tail, _ = applyTextEdit(tea.KeyMsg{Type: tea.KeyBackspace}, value, tail)
	if value != "abcd" || tail != 1 {
		t.Fatalf("backspace: value=%q tail=%d", value, tail)
	}

	value, tail, _ = applyTextEdit(tea.KeyMsg{Type: tea.KeyDelete}, value, tail)
	if value != "abc" || tail != 0 {
		t.Fatalf("delete: value=%q tail=%d", value, tail)
	}
}

func TestApplyTextEdit_HomeAndEnd(t *testing.T) {
	value, tail, _ := applyTextEdit(tea.KeyMsg{Type: tea.KeyHome}, "abcd", 0)
	if value != "abcd" || tail != 4 {
		t.Fatalf("home: value=%q tail=%d", value, tail)
	}

	value, tail, _ = applyTextEdit(tea.KeyMsg{Type: tea.KeyEnd}, value, tail)
	if value != "abcd" || tail != 0 {
		t.Fatalf("end: value=%q tail=%d", value, tail)
	}
}

func TestApplyTextEdit_UnicodeIsRuneSafe(t *testing.T) {
	value := "aé😀b"

	value, tail, _ := applyTextEdit(tea.KeyMsg{Type: tea.KeyLeft}, value, 0)
	if tail != 1 {
		t.Fatalf("tail = %d, want 1", tail)
	}

	value, _, _ = applyTextEdit(tea.KeyMsg{Type: tea.KeyBackspace}, value, tail)
	if value != "aéb" {
		t.Errorf("value = %q, want %q", value, "aéb")
	}
}

func TestApplyTextEdit_CursorRendersAtTail(t *testing.T) {
	if got := renderInputCursor("abcd", 2); got != "ab|cd" {
		t.Errorf("renderInputCursor = %q, want %q", got, "ab|cd")
	}
}

func TestRecurringListModel_PasteNameHasNoBrackets(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewRecurringListModel(store)
	model.mode = RecurringAdd
	model.field = FieldName

	newModel, _ := model.Update(pasteMsg("Clipboard Subscription"))
	model = newModel.(RecurringListModel)

	if model.inputValue != "Clipboard Subscription" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "Clipboard Subscription")
	}
}

func TestRecurringListModel_CursorEditsMonthsField(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewRecurringListModel(store)
	model.mode = RecurringAdd
	model.field = FieldMonths
	model.inputValue = "test"
	model.inputTail = 0

	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = newModel.(RecurringListModel)
	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = newModel.(RecurringListModel)
	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("X")})
	model = newModel.(RecurringListModel)

	if model.inputValue != "teXst" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "teXst")
	}
}

func TestRecurringListModel_FormViewShowsCursor(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewRecurringListModel(store)
	model.mode = RecurringAdd
	model.field = FieldName
	model.inputValue = "Netflix"

	view := model.View()
	if !strings.Contains(view, "Netflix|") {
		t.Errorf("View should render the input cursor, got:\n%s", view)
	}
}

func TestCategoryListModel_PasteHasNoBrackets(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewCategoryListModel(store)
	model.mode = CategoryListAdd

	newModel, _ := model.Update(pasteMsg("Food & Drink"))
	model = newModel.(CategoryListModel)

	if model.inputValue != "Food & Drink" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "Food & Drink")
	}
}

func TestCategoryListModel_CursorEditsInput(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewCategoryListModel(store)
	model.mode = CategoryListAdd
	model.inputValue = "test"

	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = newModel.(CategoryListModel)
	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = newModel.(CategoryListModel)
	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("X")})
	model = newModel.(CategoryListModel)

	if model.inputValue != "teXst" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "teXst")
	}

	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyDelete})
	model = newModel.(CategoryListModel)
	if model.inputValue != "teXt" {
		t.Errorf("inputValue after delete = %q, want %q", model.inputValue, "teXt")
	}
}

func TestCategoryListModel_TypesLetterK(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewCategoryListModel(store)
	model.mode = CategoryListAdd

	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	model = newModel.(CategoryListModel)

	if model.inputValue != "k" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "k")
	}
}

func TestExclusionListModel_PasteHasNoBrackets(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewExclusionListModel(store)
	model.mode = ExclusionListAdd

	newModel, _ := model.Update(pasteMsg("Whole Foods"))
	model = newModel.(ExclusionListModel)

	if model.inputValue != "Whole Foods" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "Whole Foods")
	}
}

func TestExclusionListModel_TypesLettersYAndN(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewExclusionListModel(store)
	model.mode = ExclusionListAdd

	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	model = newModel.(ExclusionListModel)
	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	model = newModel.(ExclusionListModel)

	if model.inputValue != "yn" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "yn")
	}
}

func TestExpenseListModel_SearchPasteHasNoBrackets(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewExpenseListModel(store)
	model.mode = ExpenseListSearch

	newModel, _ := model.Update(pasteMsg("coffee shop"))
	model = *newModel.(*ExpenseListModel)

	if model.searchQuery != "coffee shop" {
		t.Errorf("searchQuery = %q, want %q", model.searchQuery, "coffee shop")
	}
}

func TestExpenseListModel_SearchCursorEditsQuery(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewExpenseListModel(store)
	model.mode = ExpenseListSearch
	model.searchQuery = "test"

	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = *newModel.(*ExpenseListModel)
	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = *newModel.(*ExpenseListModel)
	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("X")})
	model = *newModel.(*ExpenseListModel)

	if model.searchQuery != "teXst" {
		t.Errorf("searchQuery = %q, want %q", model.searchQuery, "teXst")
	}
}

func TestExpenseListModel_EditPasteHasNoBrackets(t *testing.T) {
	store := &mockStoreWithExpenses{
		expenses: []storage.Expense{
			{ID: "test-1", Name: "Netflix", Amount: 10.00, Category: "Food", Date: time.Now()},
		},
		categories: []string{"Food"},
	}
	model := NewExpenseListModel(store)
	model.mode = ExpenseListEdit
	model.editField = 0
	model.editValue = "Netflix"

	newModel, _ := model.Update(pasteMsg(" Subscription"))
	model = *newModel.(*ExpenseListModel)

	if model.editValue != "Netflix Subscription" {
		t.Errorf("editValue = %q, want %q", model.editValue, "Netflix Subscription")
	}
}

func TestExpenseListModel_EditCursorInsertsMidText(t *testing.T) {
	store := &mockStoreWithExpenses{
		expenses: []storage.Expense{
			{ID: "test-1", Name: "Netflix", Amount: 10.00, Category: "Food", Date: time.Now()},
		},
		categories: []string{"Food"},
	}
	model := NewExpenseListModel(store)
	model.mode = ExpenseListEdit
	model.editField = 0
	model.editValue = "Netflix"

	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = *newModel.(*ExpenseListModel)
	newModel, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("X")})
	model = *newModel.(*ExpenseListModel)

	if model.editValue != "NetfliXx" {
		t.Errorf("editValue = %q, want %q", model.editValue, "NetfliXx")
	}
}

func TestImportPathModel_PasteHasNoBrackets(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewImportPathModel(store)
	model.mode = ImportPathEdit
	model.inputValue = "/tmp"
	model.cursorPos = 4

	newModel, _ := model.Update(pasteMsg("/expenses"))
	model = newModel.(ImportPathModel)

	if model.inputValue != "/tmp/expenses" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "/tmp/expenses")
	}
	if model.cursorPos != 13 {
		t.Errorf("cursorPos = %d, want 13", model.cursorPos)
	}
}

func TestImportPathModel_CursorPastesMidText(t *testing.T) {
	store := &mockStoreForCLI{}
	model := NewImportPathModel(store)
	model.mode = ImportPathEdit
	model.inputValue = "/ab"
	model.cursorPos = 2

	newModel, _ := model.Update(pasteMsg("X"))
	model = newModel.(ImportPathModel)

	if model.inputValue != "/aXb" {
		t.Errorf("inputValue = %q, want %q", model.inputValue, "/aXb")
	}
	if model.cursorPos != 3 {
		t.Errorf("cursorPos = %d, want 3", model.cursorPos)
	}
}
