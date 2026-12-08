# ExpenseCat

```
 /\_/\  
( $.$ )  
(  >💳 )  ExpenseCat
```

## About

ExpenseCat is a command-line expense tracker with a terminal user interface (TUI) for managing personal finances. Track expenses, import from CSV, and view monthly spending reports organized by category.

## Features

- Import expenses from CSV files
- Browse, search, and manage expenses
- View monthly spending totals by category
- **Categorize uncategorized expenses** - Suggest categories from recurring payments and similar expenses, with a manual group workflow
- **Recurring expense management** - Add, edit, and delete recurring payment schedules
- **Recurring expense status tracking** - Check if recurring payments have been made each month
- JSON file-based storage
- Terminal-based user interface (TUI)

## Installation

### Prerequisites
- Go 1.27+

### Build from source
```
go build -o bin/expensecat
```

### Quick Start
```
./bin/expensecat
```

## Usage

### Main Menu

| Option | Description |
|--------|-------------|
| **Import Expenses** | Import CSV files into the tracker |
| **Manage Expenses** | Browse, search, edit, and delete expenses (←→ to page, Home/End to jump) |
| **View Monthly Totals** | View spending reports by month and category (←→ to navigate months) |
| **View Recurring Expenses** | Check recurring payment status and drill into a payee's full expense history |
| **Categorize Expenses** | Suggest and assign categories for uncategorized expenses |
| **Settings** | Configure application settings |
| **Quit** | Exit the application |

### Text Input

Every text field supports clipboard paste. Use **←→** to move the cursor within the text, **Home**/**End** to jump to either end, and **Backspace**/**Delete** to edit. Pasted text is inserted exactly as copied, including multi-character clipboard contents.

### Manage Expenses

Use **←→** to move between pages, **Home** to jump to the first expense, **End** to jump to the last expense, **↑↓** to move the cursor, **/** to search, **c** to filter by category, and **d** to filter by date range.

### View Recurring Expenses

From the main menu, select "View Recurring Expenses" to see the recurring payments due in a month and whether each one has been paid.

- Use **←→** keys to navigate between months
- Only payments that are enabled and scheduled for the selected month are shown
- Use **↑↓** to select a recurring payment
- Each expense shows: name, amount, and paid status
- Press **Enter** to view every expense matching the selected payee across all months, paid or not
- Press **Esc** to return to the main menu from the monthly status, or back to the monthly status from a payee's expense list

Payee matching uses a case-insensitive substring match, so a recurring payment named "Netflix" also finds expenses such as "Netflix Subscription".

### Categorize Expenses

From the main menu, select "Categorize Expenses" to review and assign categories for expenses stored as **Uncategorized**. The tool proposes changes using two automatic checks, then lets you work through the remaining groups manually.

- **Recurring match** - If an uncategorized expense name contains a recurring expense name (case-insensitive), the recurring record's category is suggested. Ambiguous matches that point to different categories are skipped.
- **Like-expense match** - If an expense with the exact same name (case-insensitive) is already categorized, and all matching records agree on a single category, that category is suggested.
- **Manual groups** - Remaining uncategorized expenses are grouped by name, ordered by record count (most first). Selecting a group lets you assign one category to every record in it.

Use **a** to apply all automatic suggestions (you will be asked to confirm), **m** to open the manual groups, **r** to rescan, and **esc** to return to the main menu. Applying a suggestion only changes the category field.

### Settings

The Settings menu provides configuration options:

| Option | Description |
|--------|-------------|
| **Manage Categories** | Add, edit, and delete expense categories |
| **Recurring Expenses** | Add, edit, and delete recurring payment schedules |
| **Exclusion List** | Manage patterns to exclude during CSV import |

#### Recurring Expenses

Configure recurring payments from **Settings → Recurring Expenses**:

- **Name** - Description of the payment
- **Category** - Which category to assign matching expenses
- **Months** - Calendar months the payment occurs (`all`, or a list like `3,6,9,12` or `Jan,Mar,Jun,Sep,Dec`)
- **Enabled** - Whether the payment is active

Matching is done by comparing recurring expense names against expense names (case-insensitive substring match). Payments repeat every year on the selected months.

#### Exclusion List

Manage patterns to exclude during CSV import:

- Add new patterns to exclude matching transactions
- Remove existing patterns
- Patterns are case-insensitive and matched against transaction names

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `STORAGE_TYPE` | Storage backend (`json`) | `json` |
| `STORAGE_URL` | Storage path | `data` |
| `STORAGE_USER` | Database username | (empty) |
| `STORAGE_PASS` | Database password | (empty) |
| `STORAGE_SSL` | SSL mode (`disable`) | `disable` |
| `EXPENSE_BASE_PATH` | Import directory | `~/Downloads/Expense-Files` |

## Technology

Built with:
- **Go** - Programming language
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal user interface framework for Go

## Development

### Commands

```bash
# Build the application
go build -o bin/expensecat

# Run the application
go run .

# Run tests
go test ./...

# Run linting
go vet ./...

# Format code
go fmt ./...
```

## Future Features

- [x] **Auto-determine Categories** - Categorize uncategorized expenses from recurring payments and like-named expenses, with manual group assignment (✓ Done)
- [x] **Re-occurring Expenses cross-check** - List and report monthly expenses and if they have been paid or not (✓ Done)
- [x] **Modify Categories** - Add, edit, or remove expense categories (✓ Done)
- [x] **Modify Expenses** - Edit or delete imported expenses (✓ Done)

## License

MIT License - See LICENSE file

## Acknowledgments

This project includes code adapted from [ExpenseOwl](https://github.com/Tanq16/ExpenseOwl), licensed under the MIT License.