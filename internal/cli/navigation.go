package cli

type NavigationMsg struct {
	Destination int
	Payee       string
}

const (
	ScreenMainMenu = iota
	ScreenImport
	ScreenReport
	ScreenSettings
	ScreenExclusionList
	ScreenImportPath
	ScreenCategoryList
	ScreenExpenseList
	ScreenRecurringList
	ScreenRecurringStatus
	ScreenCategorize
)
