package storage

import (
	"regexp"
	"sort"
	"strings"
	"time"
)

// UncategorizedCategory is the category assigned to expenses with no category.
const UncategorizedCategory = "Uncategorized"

// Sources for automatic category suggestions.
const (
	SuggestionSourceRecurring   = "recurring"
	SuggestionSourceLikeExpense = "like-expense"
)

// IsUncategorized reports whether a category should be treated as missing.
// Both an empty category and the Uncategorized sentinel (in any casing) count.
func IsUncategorized(category string) bool {
	trimmed := strings.TrimSpace(category)
	return trimmed == "" || strings.EqualFold(trimmed, UncategorizedCategory)
}

// CategorySuggestion is a proposed category for a single uncategorized expense.
type CategorySuggestion struct {
	ExpenseID   string
	ExpenseName string
	Amount      float64
	Date        time.Time
	Category    string
	Source      string
	Detail      string
}

// UncategorizedGroup is a set of uncategorized expenses that share a name.
type UncategorizedGroup struct {
	Name       string
	Count      int
	Total      float64
	ExpenseIDs []string
}

// CategorizationPlan describes automatic suggestions and the remaining manual
// groups for every uncategorized expense.
type CategorizationPlan struct {
	Scanned     int
	Suggestions []CategorySuggestion
	Groups      []UncategorizedGroup
}

type categoryEvidence struct {
	categories map[string]struct{}
	sampleName string
}

// BuildCategorizationPlan inspects expenses and recurring records and returns
// the automatic suggestions (checks 1 and 2) plus manual groups (check 3).
func BuildCategorizationPlan(expenses []Expense, recurring []RecurringExpense) CategorizationPlan {
	plan := CategorizationPlan{}
	uncategorized := make([]Expense, 0)
	evidenceByName := make(map[string]*categoryEvidence)

	for _, exp := range expenses {
		if IsUncategorized(exp.Category) {
			uncategorized = append(uncategorized, exp)
			continue
		}

		key := categoryNameKey(exp.Name)
		evidence, ok := evidenceByName[key]
		if !ok {
			evidence = &categoryEvidence{
				categories: make(map[string]struct{}),
				sampleName: exp.Name,
			}
			evidenceByName[key] = evidence
		}
		evidence.categories[exp.Category] = struct{}{}
	}

	plan.Scanned = len(uncategorized)
	covered := make([]bool, len(uncategorized))

	// Check 1: match the expense name against recurring expense names.
	for i, exp := range uncategorized {
		category, detail, ok := recurringCategoryFor(exp.Name, recurring)
		if !ok {
			continue
		}
		plan.Suggestions = append(plan.Suggestions, newSuggestion(
			exp, category, SuggestionSourceRecurring, detail,
		))
		covered[i] = true
	}

	// Check 2: match the exact expense name to an already-categorized expense
	// that resolves to a single category.
	for i, exp := range uncategorized {
		if covered[i] {
			continue
		}
		evidence, ok := evidenceByName[categoryNameKey(exp.Name)]
		if !ok || len(evidence.categories) != 1 {
			continue
		}
		category := ""
		for c := range evidence.categories {
			category = c
		}
		plan.Suggestions = append(plan.Suggestions, newSuggestion(
			exp, category, SuggestionSourceLikeExpense, evidence.sampleName,
		))
	}

	sort.SliceStable(plan.Suggestions, func(i, j int) bool {
		left := strings.ToLower(plan.Suggestions[i].ExpenseName)
		right := strings.ToLower(plan.Suggestions[j].ExpenseName)
		if left != right {
			return left < right
		}
		return plan.Suggestions[i].ExpenseID < plan.Suggestions[j].ExpenseID
	})

	plan.Groups = buildUncategorizedGroups(uncategorized)
	return plan
}

func newSuggestion(exp Expense, category, source, detail string) CategorySuggestion {
	return CategorySuggestion{
		ExpenseID:   exp.ID,
		ExpenseName: exp.Name,
		Amount:      exp.Amount,
		Date:        exp.Date,
		Category:    category,
		Source:      source,
		Detail:      detail,
	}
}

// recurringCategoryFor returns the single category shared by all matching
// recurring records. Substring matching mirrors the recurring status screen.
// Ambiguous matches with different categories are skipped.
func recurringCategoryFor(name string, recurring []RecurringExpense) (string, string, bool) {
	nameLower := strings.ToLower(strings.TrimSpace(name))
	if nameLower == "" {
		return "", "", false
	}

	matched := make(map[string]struct{})
	detail := ""
	for _, rec := range recurring {
		if IsUncategorized(rec.Category) {
			continue
		}
		recName := strings.ToLower(strings.TrimSpace(rec.Name))
		if recName == "" || !strings.Contains(nameLower, recName) {
			continue
		}
		matched[rec.Category] = struct{}{}
		if detail == "" || len(recName) > len(strings.ToLower(strings.TrimSpace(detail))) {
			detail = rec.Name
		}
	}

	if len(matched) != 1 {
		return "", "", false
	}
	category := ""
	for c := range matched {
		category = c
	}
	return category, detail, true
}

func buildUncategorizedGroups(expenses []Expense) []UncategorizedGroup {
	byKey := make(map[string]*UncategorizedGroup)
	order := make([]string, 0)

	for _, exp := range expenses {
		key := categoryNameKey(exp.Name)
		group, ok := byKey[key]
		if !ok {
			group = &UncategorizedGroup{Name: exp.Name}
			byKey[key] = group
			order = append(order, key)
		}
		group.Count++
		group.Total += exp.Amount
		group.ExpenseIDs = append(group.ExpenseIDs, exp.ID)
	}

	groups := make([]UncategorizedGroup, 0, len(order))
	for _, key := range order {
		groups = append(groups, *byKey[key])
	}

	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].Count != groups[j].Count {
			return groups[i].Count > groups[j].Count
		}
		if groups[i].Total != groups[j].Total {
			return groups[i].Total > groups[j].Total
		}
		return strings.ToLower(groups[i].Name) < strings.ToLower(groups[j].Name)
	})

	return groups
}

var (
	authorizedOnDateRE = regexp.MustCompile(`\bauthorized on \d{1,2}[ /-]\d{1,2}(?:[ /-]\d{2,4})?\b`)
	onDateRE           = regexp.MustCompile(`\bon \d{1,2}[ /-]\d{1,2}(?:[ /-]\d{2,4})?\b`)
	cardNumberRE       = regexp.MustCompile(`\bcard\s+\d+\b`)
	dateTokenRE        = regexp.MustCompile(`\b\d{1,2}[/-]\d{1,2}(?:[/-]\d{2,4})?\b`)
	nonAlphaNumRE      = regexp.MustCompile(`[^a-z0-9]+`)
	digitRE            = regexp.MustCompile(`\d`)
	letterRE           = regexp.MustCompile(`[a-z]`)
)

var merchantAliases = map[string]string{
	"amzn":   "amazon",
	"amazon": "amazon",
	"venmo":  "venmo",
}

var groupingStopWords = map[string]struct{}{
	"authorized": {},
	"purchase":   {},
	"payment":    {},
	"pos":        {},
	"debit":      {},
	"card":       {},
	"ach":        {},
	"transfer":   {},
	"withdrawal": {},
	"money":      {},
	"on":         {},
	"the":        {},
	"and":        {},
	"inc":        {},
	"llc":        {},
	"co":         {},
	"com":        {},
	"www":        {},
	"us":         {},
	"bill":       {},
}

// NormalizeExpenseNameForGrouping returns a normalized key for grouping similar
// transaction descriptions. It strips volatile bank metadata (dates, reference
// numbers, card numbers) and common merchant aliases/noise.
func NormalizeExpenseNameForGrouping(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	if s == "" {
		return ""
	}

	s = authorizedOnDateRE.ReplaceAllString(s, " ")
	s = onDateRE.ReplaceAllString(s, " ")
	s = cardNumberRE.ReplaceAllString(s, " ")
	s = dateTokenRE.ReplaceAllString(s, " ")
	s = nonAlphaNumRE.ReplaceAllString(s, " ")

	tokens := strings.Fields(s)
	normalized := make([]string, 0, len(tokens))

	for _, token := range tokens {
		if isVolatileReferenceToken(token) {
			continue
		}
		if _, isStop := groupingStopWords[token]; isStop {
			continue
		}

		if alias, ok := merchantAliases[token]; ok {
			token = alias
		} else if token == "mktp" || token == "marketplace" || token == "mkplace" {
			token = "marketplace"
		}

		normalized = append(normalized, token)
	}

	// Collapse consecutive duplicates after aliasing/cleanup.
	collapsed := make([]string, 0, len(normalized))
	for _, token := range normalized {
		if len(collapsed) > 0 && collapsed[len(collapsed)-1] == token {
			continue
		}
		collapsed = append(collapsed, token)
	}

	if len(collapsed) == 0 {
		return strings.Join(strings.Fields(nonAlphaNumRE.ReplaceAllString(strings.ToLower(name), " ")), " ")
	}

	// Merchant-specific collapsing for common noisy descriptors.
	if hasToken(collapsed, "amazon") {
		if hasToken(collapsed, "prime") {
			return "amazon prime"
		}
		return "amazon"
	}

	return strings.Join(collapsed, " ")
}

func hasToken(tokens []string, want string) bool {
	for _, t := range tokens {
		if t == want {
			return true
		}
	}
	return false
}

func isVolatileReferenceToken(token string) bool {
	digitCount := len(digitRE.FindAllString(token, -1))
	if digitCount == 0 {
		return false
	}
	if !letterRE.MatchString(token) {
		return digitCount >= 4
	}
	// Mixed alphanumerics with many digits are usually refs like S356118125698629.
	return digitCount >= 6
}

func categoryNameKey(name string) string {
	key := NormalizeExpenseNameForGrouping(name)
	if key != "" {
		return key
	}
	return strings.ToLower(strings.TrimSpace(name))
}
