package cli

import (
	"expensecat/internal/storage"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

const defaultBasePath = "~/Downloads/Expense-Files"

type AppModel struct {
	currentScreen        int
	store                storage.Storage
	basePath             string
	mainMenu             MainMenuModel
	importModel          ImportModel
	reportModel          ReportModel
	settingsModel        SettingsModel
	exclusionModel       ExclusionListModel
	importPathModel      ImportPathModel
	categoryModel        CategoryListModel
	expenseListModel     ExpenseListModel
	recurringModel       RecurringListModel
	recurringStatusModel RecurringStatusModel
	categorizeModel      CategorizeModel
}

func NewAppModel(store storage.Storage) AppModel {
	return AppModel{
		currentScreen:        ScreenMainMenu,
		store:                store,
		basePath:             getBasePath(store),
		mainMenu:             NewMainMenuModel(),
		importModel:          NewImportModel(store, getBasePath(store)),
		reportModel:          NewReportModel(store),
		settingsModel:        NewSettingsModel(store),
		exclusionModel:       NewExclusionListModel(store),
		importPathModel:      NewImportPathModel(store),
		categoryModel:        NewCategoryListModel(store),
		expenseListModel:     NewExpenseListModel(store),
		recurringModel:       NewRecurringListModel(store),
		recurringStatusModel: NewRecurringStatusModel(store),
		categorizeModel:      NewCategorizeModel(store),
	}
}

func getBasePath(store storage.Storage) string {
	if store != nil {
		if path, err := store.GetImportPath(); err == nil && path != "" {
			return path
		}
	}
	path := os.Getenv("EXPENSE_BASE_PATH")
	if path != "" {
		return path
	}
	return defaultBasePath
}

func (m AppModel) Init() tea.Cmd {
	return m.mainMenu.Init()
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case NavigationMsg:
		previousScreen := m.currentScreen
		m.currentScreen = msg.Destination
		switch msg.Destination {
		case ScreenImport:
			m.basePath = getBasePath(m.store)
			m.importModel = NewImportModel(m.store, m.basePath)
		case ScreenReport:
			m.reportModel = NewReportModel(m.store)
			m.reportModel.executeReport()
		case ScreenSettings:
			m.settingsModel = NewSettingsModel(m.store)
		case ScreenExclusionList:
			m.exclusionModel = NewExclusionListModel(m.store)
		case ScreenImportPath:
			m.importPathModel = NewImportPathModel(m.store)
		case ScreenCategoryList:
			m.categoryModel = NewCategoryListModel(m.store)
		case ScreenExpenseList:
			if msg.Payee != "" {
				m.expenseListModel = NewExpenseListModelForPayee(m.store, msg.Payee)
			} else {
				m.expenseListModel = NewExpenseListModel(m.store)
			}
		case ScreenRecurringList:
			m.recurringModel = NewRecurringListModel(m.store)
		case ScreenRecurringStatus:
			if previousScreen == ScreenExpenseList {
				m.recurringStatusModel.executeQuery()
			} else {
				m.recurringStatusModel = NewRecurringStatusModel(m.store)
			}
		case ScreenCategorize:
			m.categorizeModel = NewCategorizeModel(m.store)
		}
		return m, nil

	case tea.KeyMsg:
		switch m.currentScreen {
		case ScreenMainMenu:
			newModel, cmd := m.mainMenu.Update(msg)
			m.mainMenu = newModel.(MainMenuModel)
			if m.mainMenu.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenImport:
			newModel, cmd := m.importModel.Update(msg)
			m.importModel = newModel.(ImportModel)
			if m.importModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenReport:
			newModel, cmd := m.reportModel.Update(msg)
			m.reportModel = newModel.(ReportModel)
			if m.reportModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenSettings:
			newModel, cmd := m.settingsModel.Update(msg)
			m.settingsModel = newModel.(SettingsModel)
			if m.settingsModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenExclusionList:
			newModel, cmd := m.exclusionModel.Update(msg)
			m.exclusionModel = newModel.(ExclusionListModel)
			if m.exclusionModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenImportPath:
			newModel, cmd := m.importPathModel.Update(msg)
			m.importPathModel = newModel.(ImportPathModel)
			if m.importPathModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenCategoryList:
			newModel, cmd := m.categoryModel.Update(msg)
			m.categoryModel = newModel.(CategoryListModel)
			if m.categoryModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenExpenseList:
			newModel, cmd := m.expenseListModel.Update(msg)
			m.expenseListModel = *newModel.(*ExpenseListModel)
			if m.expenseListModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenRecurringList:
			newModel, cmd := m.recurringModel.Update(msg)
			m.recurringModel = newModel.(RecurringListModel)
			if m.recurringModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenRecurringStatus:
			newModel, cmd := m.recurringStatusModel.Update(msg)
			m.recurringStatusModel = newModel.(RecurringStatusModel)
			if m.recurringStatusModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd

		case ScreenCategorize:
			newModel, cmd := m.categorizeModel.Update(msg)
			m.categorizeModel = newModel.(CategorizeModel)
			if m.categorizeModel.IsQuitting() {
				return m, tea.Quit
			}
			return m, cmd
		}
		return m, nil
	}

	switch m.currentScreen {
	case ScreenMainMenu:
		newModel, _ := m.mainMenu.Update(msg)
		m.mainMenu = newModel.(MainMenuModel)
	case ScreenImport:
		newModel, _ := m.importModel.Update(msg)
		m.importModel = newModel.(ImportModel)
	case ScreenReport:
		newModel, _ := m.reportModel.Update(msg)
		m.reportModel = newModel.(ReportModel)
	case ScreenSettings:
		newModel, _ := m.settingsModel.Update(msg)
		m.settingsModel = newModel.(SettingsModel)
	case ScreenExclusionList:
		newModel, _ := m.exclusionModel.Update(msg)
		m.exclusionModel = newModel.(ExclusionListModel)
	case ScreenImportPath:
		newModel, _ := m.importPathModel.Update(msg)
		m.importPathModel = newModel.(ImportPathModel)
	case ScreenExpenseList:
		newModel, _ := m.expenseListModel.Update(msg)
		m.expenseListModel = *newModel.(*ExpenseListModel)
	case ScreenRecurringList:
		newModel, _ := m.recurringModel.Update(msg)
		m.recurringModel = newModel.(RecurringListModel)
	case ScreenRecurringStatus:
		newModel, _ := m.recurringStatusModel.Update(msg)
		m.recurringStatusModel = newModel.(RecurringStatusModel)
	case ScreenCategorize:
		newModel, _ := m.categorizeModel.Update(msg)
		m.categorizeModel = newModel.(CategorizeModel)
	}

	return m, nil
}

func (m AppModel) View() string {
	switch m.currentScreen {
	case ScreenMainMenu:
		return m.mainMenu.View()
	case ScreenImport:
		return m.importModel.View()
	case ScreenReport:
		return m.reportModel.View()
	case ScreenSettings:
		return m.settingsModel.View()
	case ScreenExclusionList:
		return m.exclusionModel.View()
	case ScreenImportPath:
		return m.importPathModel.View()
	case ScreenCategoryList:
		return m.categoryModel.View()
	case ScreenExpenseList:
		return m.expenseListModel.View()
	case ScreenRecurringList:
		return m.recurringModel.View()
	case ScreenRecurringStatus:
		return m.recurringStatusModel.View()
	case ScreenCategorize:
		return m.categorizeModel.View()
	default:
		return "Unknown screen\n"
	}
}

func RunApp(store storage.Storage) error {
	model := NewAppModel(store)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running application: %w", err)
	}

	return nil
}
