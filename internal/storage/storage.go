package storage

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Storage interface for all storage types
type Storage interface {
	Close() error
	GetConfig() (*Config, error)

	// Basic Config Updates
	GetCategories() ([]string, error)
	UpdateCategories(categories []string) error
	// GetTags() ([]string, error)
	// UpdateTags(tags []string) error
	GetCurrency() (string, error)
	UpdateCurrency(currency string) error
	GetStartDate() (int, error)
	UpdateStartDate(startDate int) error

	// Exclusion List
	GetExclusionList() ([]string, error)
	AddExclusion(pattern string) error
	RemoveExclusion(pattern string) error
	UpdateExclusionList(list []string) error

	// Import Path
	GetImportPath() (string, error)
	UpdateImportPath(path string) error

	// Recurring Expenses
	GetRecurringExpenses() ([]RecurringExpense, error)
	GetRecurringExpense(id string) (RecurringExpense, error)
	AddRecurringExpense(recurringExpense RecurringExpense) error
	RemoveRecurringExpense(id string, removeAll bool) error
	UpdateRecurringExpense(id string, recurringExpense RecurringExpense, updateAll bool) error

	// Expenses
	GetAllExpenses(startDate, endDate *time.Time) ([]Expense, error)
	GetExpense(id string) (Expense, error)
	AddExpense(expense Expense) error
	RemoveExpense(id string) error
	AddMultipleExpenses(expenses []Expense) error
	RemoveMultipleExpenses(ids []string) error
	UpdateExpense(id string, expense Expense) error

	// Potential Future Feature: Multi-currency
	// GetConversions() (map[string]float64, error)
	// UpdateConversions(conversions map[string]float64) error
}

// config for expense data
type Config struct {
	Categories        []string           `json:"categories"`
	Currency          string             `json:"currency"`
	StartDate         int                `json:"startDate"`
	RecurringExpenses []RecurringExpense `json:"recurringExpenses"`
	ExclusionList     []string           `json:"exclusionList"`
	ImportPath        string             `json:"importPath"`
}

type RecurringExpense struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	Tags      []string  `json:"tags"`
	Category  string    `json:"category"`
	StartDate time.Time `json:"startDate"` // date of the first occurrence
	Months    []int     `json:"months"`    // calendar months (1-12); empty is treated as all months
	Enabled   bool      `json:"enabled"`

	// Deprecated: retained so configs written by older versions can be migrated.
	// New records are always stored as monthly schedules with Months/Enabled.
	Interval    string `json:"interval,omitempty"`
	Occurrences int    `json:"occurrences,omitempty"`
}

// IntervalMonthly is the only schedule interval supported by recurring expenses.
const IntervalMonthly = "monthly"

// AllMonths returns every calendar month.
func AllMonths() []int {
	return []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
}

// NormalizeMonths sorts a month list, removes duplicates, and drops invalid values.
func NormalizeMonths(months []int) []int {
	seen := make(map[int]bool, len(months))
	normalized := make([]int, 0, len(months))
	for _, m := range months {
		if m < 1 || m > 12 || seen[m] {
			continue
		}
		seen[m] = true
		normalized = append(normalized, m)
	}
	slices.Sort(normalized)
	return normalized
}

// Normalize converts legacy interval-based schedules into the monthly-months
// model and keeps the deprecated compatibility fields in sync.
func (e *RecurringExpense) Normalize() {
	if len(e.Months) == 0 {
		if strings.EqualFold(e.Interval, "yearly") && !e.StartDate.IsZero() {
			e.Months = []int{int(e.StartDate.Month())}
		} else {
			e.Months = AllMonths()
		}
	} else {
		e.Months = NormalizeMonths(e.Months)
	}

	// Legacy records used Occurrences >= 2 to mean "enabled".
	if !e.Enabled && e.Occurrences >= 2 {
		e.Enabled = true
	}

	e.Interval = IntervalMonthly
	if e.Enabled {
		if e.Occurrences < 2 {
			e.Occurrences = 12
		}
	} else {
		e.Occurrences = 0
	}
}

// IsDueIn reports whether the recurring expense is enabled and scheduled for
// the given calendar month. Recurring expenses repeat every year, so the year
// is not part of the schedule; the start date is only used to migrate legacy
// interval-based records.
func (e RecurringExpense) IsDueIn(month int) bool {
	e.Normalize()
	return e.Enabled && slices.Contains(e.Months, month)
}

type BackendType string

const (
	BackendTypeJSON     BackendType = "json"
	BackendTypePostgres BackendType = "postgres"
	BackendTypeSQLite   BackendType = "sqlite"
)

// config for the storage backend
type SystemConfig struct {
	StorageURL  string
	StorageType BackendType
	StorageUser string
	StoragePass string
	StorageSSL  string
}

// expense struct
type Expense struct {
	ID          string    `json:"id"`
	RecurringID string    `json:"recurringID"`
	Name        string    `json:"name"`
	Tags        []string  `json:"tags"`
	Category    string    `json:"category"`
	Amount      float64   `json:"amount"`
	Currency    string    `json:"currency"`
	Date        time.Time `json:"date"`
}

func (c *Config) SetBaseConfig() {
	c.Categories = defaultCategories
	c.Currency = "usd"
	c.StartDate = 1
	c.RecurringExpenses = []RecurringExpense{}
	c.ExclusionList = []string{"ACH DEPOSIT"}
	c.ImportPath = "~/Downloads/Expense-Files"
}

func (c *SystemConfig) SetStorageConfig() {
	c.StorageType = backendTypeFromEnv(os.Getenv("STORAGE_TYPE"))
	c.StorageURL = backendURLFromEnv(os.Getenv("STORAGE_URL"))
	c.StorageSSL = backendSSLFromEnv(os.Getenv("STORAGE_SSL"))
	c.StorageUser = os.Getenv("STORAGE_USER")
	c.StoragePass = os.Getenv("STORAGE_PASS")
}

func backendTypeFromEnv(env string) BackendType {
	switch env {
	case "json":
		return BackendTypeJSON
	case "postgres":
		return BackendTypePostgres
	case "sqlite":
		return BackendTypeSQLite
	default:
		return BackendTypeJSON
	}
}

func backendURLFromEnv(env string) string {
	if env == "" {
		return "data"
	}
	return env
}

func backendSSLFromEnv(env string) string {
	switch env {
	case "disable", "require", "verify-full", "verify-ca":
		return env
	default:
		return "disable"
	}
}

// initializes the storage backend
func InitializeStorage() (Storage, error) {
	baseConfig := SystemConfig{}
	baseConfig.SetStorageConfig()
	switch baseConfig.StorageType {
	case BackendTypeJSON:
		return InitializeJsonStore(baseConfig)
		// case BackendTypePostgres:
		// 	return InitializePostgresStore(baseConfig)
		// case BackendTypeSQLite:
		// 	return InitializeSQLiteStore(baseConfig)
	}
	return nil, fmt.Errorf("invalid data store: %s", baseConfig.StorageType)
}

var REInvalidChars *regexp.Regexp = regexp.MustCompile(`[^\p{L}\p{N}\s.,\-'_!"]`)
var RERepeatingSpaces *regexp.Regexp = regexp.MustCompile(`\s+`)

// allows readable chars like unicode, otherwise replaces with whitespace
func SanitizeString(s string) string {
	sanitized := REInvalidChars.ReplaceAllString(s, " ")
	sanitized = RERepeatingSpaces.ReplaceAllString(sanitized, " ")
	return strings.TrimSpace(sanitized)
}

func ValidateCategory(category string) (string, error) {
	sanitized := SanitizeString(category)
	if sanitized == "" {
		return "", fmt.Errorf("category name cannot be empty or contain only invalid characters")
	}
	return sanitized, nil
}

func (e *Expense) Validate() error {
	e.Name = SanitizeString(e.Name)
	if e.Name == "" {
		return fmt.Errorf("expense 'name' cannot be empty")
	}
	if e.Category == "" {
		e.Category = "Uncategorized"
	}
	if e.Amount == 0 {
		return fmt.Errorf("expense 'amount' cannot be 0")
	}
	// if e.Currency == "" {
	// 	return fmt.Errorf("expense 'currency' cannot be empty")
	// }
	if len(e.Tags) > 0 {
		var cleanedTags []string
		for _, tag := range e.Tags {
			sanitizedTag := SanitizeString(tag)
			if sanitizedTag != "" {
				cleanedTags = append(cleanedTags, sanitizedTag)
			}
		}
		e.Tags = cleanedTags
	}
	if e.Date.IsZero() {
		return fmt.Errorf("expense 'date' cannot be empty")
	}
	return nil
}

func (e *RecurringExpense) Validate() error {
	e.Normalize()
	e.Name = SanitizeString(e.Name)
	if e.Name == "" {
		return fmt.Errorf("recurring expense 'name' cannot be empty")
	}
	if e.Category == "" {
		return fmt.Errorf("recurring expense 'category' cannot be empty")
	}
	if len(e.Tags) > 0 {
		var cleanedTags []string
		for _, tag := range e.Tags {
			sanitizedTag := SanitizeString(tag)
			if sanitizedTag != "" {
				cleanedTags = append(cleanedTags, sanitizedTag)
			}
		}
		e.Tags = cleanedTags
	}
	if len(e.Months) == 0 {
		return fmt.Errorf("at least one month must be selected")
	}
	for _, month := range e.Months {
		if month < 1 || month > 12 {
			return fmt.Errorf("invalid month %d: must be between 1 and 12", month)
		}
	}
	return nil
}

// variables
var defaultCategories = []string{
	"Food",
	"Groceries",
	"Travel",
	"Rent",
	"Utilities",
	"Entertainment",
	"Healthcare",
	"Shopping",
	"Miscellaneous",
	"Income",
}

var SupportedCurrencies = []string{
	"usd", // US Dollar
	"eur", // Euro
	"gbp", // British Pound
	"jpy", // Japanese Yen
	"cny", // Chinese Yuan
	"krw", // Korean Won
	"inr", // Indian Rupee
	"rub", // Russian Ruble
	"brl", // Brazilian Real
	"zar", // South African Rand
	"aed", // UAE Dirham
	"aud", // Australian Dollar
	"cad", // Canadian Dollar
	"chf", // Swiss Franc
	"hkd", // Hong Kong Dollar
	"bdt", // Bangladeshi Taka
	"sgd", // Singapore Dollar
	"thb", // Thai Baht
	"try", // Turkish Lira
	"mxn", // Mexican Peso
	"php", // Philippine Peso
	"pln", // Polish Złoty
	"sek", // Swedish Krona
	"nzd", // New Zealand Dollar
	"dkk", // Danish Krone
	"idr", // Indonesian Rupiah
	"ils", // Israeli New Shekel
	"vnd", // Vietnamese Dong
	"myr", // Malaysian Ringgit
	"mad", // Moroccan Dirham
}
