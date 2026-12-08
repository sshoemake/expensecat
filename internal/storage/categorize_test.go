package storage

import (
	"testing"
	"time"
)

func TestIsUncategorized(t *testing.T) {
	tests := []struct {
		category string
		want     bool
	}{
		{category: "", want: true},
		{category: "Uncategorized", want: true},
		{category: "uncategorized", want: true},
		{category: " Uncategorized ", want: true},
		{category: "Food", want: false},
		{category: "Uncategorized Food", want: false},
	}

	for _, tt := range tests {
		if got := IsUncategorized(tt.category); got != tt.want {
			t.Errorf("IsUncategorized(%q) = %v, want %v", tt.category, got, tt.want)
		}
	}
}

func TestBuildCategorizationPlan_RecurringTakesPrecedence(t *testing.T) {
	date := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "uncat", Name: "Netflix Subscription", Category: "Uncategorized", Amount: 15.99, Date: date},
		{ID: "cat", Name: "Netflix Subscription", Category: "Food", Amount: 15.99, Date: date},
	}
	recurring := []RecurringExpense{
		{ID: "rec-1", Name: "Netflix", Category: "Entertainment"},
	}

	plan := BuildCategorizationPlan(expenses, recurring)

	if plan.Scanned != 1 {
		t.Fatalf("Scanned = %d, want 1", plan.Scanned)
	}
	if len(plan.Suggestions) != 1 {
		t.Fatalf("len(Suggestions) = %d, want 1", len(plan.Suggestions))
	}

	suggestion := plan.Suggestions[0]
	if suggestion.ExpenseID != "uncat" {
		t.Errorf("ExpenseID = %q, want %q", suggestion.ExpenseID, "uncat")
	}
	if suggestion.Category != "Entertainment" {
		t.Errorf("Category = %q, want %q", suggestion.Category, "Entertainment")
	}
	if suggestion.Source != SuggestionSourceRecurring {
		t.Errorf("Source = %q, want %q", suggestion.Source, SuggestionSourceRecurring)
	}
	if suggestion.Detail != "Netflix" {
		t.Errorf("Detail = %q, want %q", suggestion.Detail, "Netflix")
	}
}

func TestBuildCategorizationPlan_LikeExpense(t *testing.T) {
	date := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "cat1", Name: "Coffee Shop", Category: "Food", Amount: 5, Date: date},
		{ID: "cat2", Name: "Coffee Shop", Category: "Food", Amount: 6, Date: date},
		{ID: "uncat", Name: "coffee shop", Category: "", Amount: 7, Date: date},
	}

	plan := BuildCategorizationPlan(expenses, nil)

	if plan.Scanned != 1 {
		t.Fatalf("Scanned = %d, want 1", plan.Scanned)
	}
	if len(plan.Suggestions) != 1 {
		t.Fatalf("len(Suggestions) = %d, want 1", len(plan.Suggestions))
	}

	suggestion := plan.Suggestions[0]
	if suggestion.Category != "Food" {
		t.Errorf("Category = %q, want %q", suggestion.Category, "Food")
	}
	if suggestion.Source != SuggestionSourceLikeExpense {
		t.Errorf("Source = %q, want %q", suggestion.Source, SuggestionSourceLikeExpense)
	}
	if suggestion.Detail != "Coffee Shop" {
		t.Errorf("Detail = %q, want %q", suggestion.Detail, "Coffee Shop")
	}
}

func TestBuildCategorizationPlan_LikeExpenseRequiresSingleCategory(t *testing.T) {
	date := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "cat1", Name: "Coffee Shop", Category: "Food", Amount: 5, Date: date},
		{ID: "cat2", Name: "Coffee Shop", Category: "Travel", Amount: 6, Date: date},
		{ID: "uncat", Name: "Coffee Shop", Category: "Uncategorized", Amount: 7, Date: date},
	}

	plan := BuildCategorizationPlan(expenses, nil)

	if len(plan.Suggestions) != 0 {
		t.Fatalf("len(Suggestions) = %d, want 0", len(plan.Suggestions))
	}
	if len(plan.Groups) != 1 || plan.Groups[0].Count != 1 {
		t.Fatalf("Groups = %+v, want one group with 1 record", plan.Groups)
	}
}

func TestBuildCategorizationPlan_LikeExpenseRequiresExactName(t *testing.T) {
	date := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "cat", Name: "Coffee Shop 2", Category: "Food", Amount: 5, Date: date},
		{ID: "uncat", Name: "Coffee Shop", Category: "", Amount: 7, Date: date},
	}

	plan := BuildCategorizationPlan(expenses, nil)

	if len(plan.Suggestions) != 0 {
		t.Fatalf("len(Suggestions) = %d, want 0", len(plan.Suggestions))
	}
}

func TestBuildCategorizationPlan_AmbiguousRecurring(t *testing.T) {
	date := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "uncat", Name: "Amazon Prime Membership", Category: "", Amount: 14.99, Date: date},
	}
	recurring := []RecurringExpense{
		{ID: "rec-1", Name: "Amazon", Category: "Shopping"},
		{ID: "rec-2", Name: "Amazon Prime", Category: "Entertainment"},
	}

	plan := BuildCategorizationPlan(expenses, recurring)

	if len(plan.Suggestions) != 0 {
		t.Fatalf("len(Suggestions) = %d, want 0 for ambiguous recurring matches", len(plan.Suggestions))
	}
}

func TestBuildCategorizationPlan_IgnoresUncategorizedRecurring(t *testing.T) {
	date := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "uncat", Name: "Netflix", Category: "", Amount: 15.99, Date: date},
	}
	recurring := []RecurringExpense{
		{ID: "rec-1", Name: "Netflix", Category: "Uncategorized"},
	}

	plan := BuildCategorizationPlan(expenses, recurring)

	if len(plan.Suggestions) != 0 {
		t.Fatalf("len(Suggestions) = %d, want 0", len(plan.Suggestions))
	}
}

func TestBuildCategorizationPlan_GroupsSortedByCountThenTotal(t *testing.T) {
	date := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "g1", Name: "Gamma", Category: "", Amount: 1, Date: date},
		{ID: "g2", Name: "Gamma", Category: "", Amount: 1, Date: date},
		{ID: "g3", Name: "Gamma", Category: "", Amount: 1, Date: date},
		{ID: "b1", Name: "Beta", Category: "", Amount: 15, Date: date},
		{ID: "b2", Name: "Beta", Category: "", Amount: 15, Date: date},
		{ID: "a1", Name: "Alpha", Category: "", Amount: 5, Date: date},
		{ID: "a2", Name: "Alpha", Category: "", Amount: 5, Date: date},
		{ID: "c1", Name: "Coffee Shop", Category: "Uncategorized", Amount: 2, Date: date},
		{ID: "c2", Name: "coffee shop", Category: "", Amount: 3, Date: date},
	}

	plan := BuildCategorizationPlan(expenses, nil)

	if plan.Scanned != 9 {
		t.Fatalf("Scanned = %d, want 9", plan.Scanned)
	}
	if len(plan.Groups) != 4 {
		t.Fatalf("len(Groups) = %d, want 4", len(plan.Groups))
	}

	wantNames := []string{"Gamma", "Beta", "Alpha", "Coffee Shop"}
	for i, want := range wantNames {
		if plan.Groups[i].Name != want {
			t.Errorf("Groups[%d].Name = %q, want %q", i, plan.Groups[i].Name, want)
		}
	}

	if plan.Groups[0].Count != 3 || plan.Groups[0].Total != 3 {
		t.Errorf("Gamma group = %+v, want count 3 total 3", plan.Groups[0])
	}
	if plan.Groups[1].Total != 30 {
		t.Errorf("Beta total = %.2f, want 30", plan.Groups[1].Total)
	}
	if plan.Groups[2].Total != 10 {
		t.Errorf("Alpha total = %.2f, want 10", plan.Groups[2].Total)
	}

	coffee := plan.Groups[3]
	if coffee.Count != 2 || coffee.Total != 5 {
		t.Errorf("Coffee Shop group = %+v, want count 2 total 5", coffee)
	}
	if len(coffee.ExpenseIDs) != 2 || coffee.ExpenseIDs[0] != "c1" || coffee.ExpenseIDs[1] != "c2" {
		t.Errorf("Coffee Shop ExpenseIDs = %v, want [c1 c2]", coffee.ExpenseIDs)
	}
}

func TestBuildCategorizationPlan_NoUncategorizedExpenses(t *testing.T) {
	expenses := []Expense{
		{ID: "cat", Name: "Coffee", Category: "Food", Amount: 5, Date: time.Now()},
	}

	plan := BuildCategorizationPlan(expenses, nil)

	if plan.Scanned != 0 {
		t.Errorf("Scanned = %d, want 0", plan.Scanned)
	}
	if len(plan.Suggestions) != 0 {
		t.Errorf("len(Suggestions) = %d, want 0", len(plan.Suggestions))
	}
	if len(plan.Groups) != 0 {
		t.Errorf("len(Groups) = %d, want 0", len(plan.Groups))
	}
}

func TestNormalizeExpenseNameForGrouping_Venmo(t *testing.T) {
	a := "MONEY TRANSFER AUTHORIZED ON 04 27 VENMO Jose Faustino New York NY S356118125698629 CARD 9205"
	b := "MONEY TRANSFER AUTHORIZED ON 05 26 VENMO Jose Faustino New York NY S386147009742040 CARD 9205"

	gotA := NormalizeExpenseNameForGrouping(a)
	gotB := NormalizeExpenseNameForGrouping(b)

	want := "venmo jose faustino new york ny"
	if gotA != want {
		t.Fatalf("NormalizeExpenseNameForGrouping(a) = %q, want %q", gotA, want)
	}
	if gotB != want {
		t.Fatalf("NormalizeExpenseNameForGrouping(b) = %q, want %q", gotB, want)
	}
}

func TestNormalizeExpenseNameForGrouping_Amazon(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"AMAZON.COM*123ABC Amzn.com/bill WA", "amazon"},
		{"AMZN Mktp US*2K7XYZ Seattle WA", "amazon"},
		{"PURCHASE AUTHORIZED ON 01/02 AMAZON MARKETPLACE SEATTLE WA CARD 1111", "amazon"},
		{"Amazon Prime*2K7XYZ 888-280-4331 WA", "amazon prime"},
	}

	for _, tt := range tests {
		if got := NormalizeExpenseNameForGrouping(tt.name); got != tt.want {
			t.Errorf("NormalizeExpenseNameForGrouping(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestBuildCategorizationPlan_GroupsNormalizedNames(t *testing.T) {
	date := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "v1", Name: "MONEY TRANSFER AUTHORIZED ON 04 27 VENMO Jose Faustino New York NY S356118125698629 CARD 9205", Category: "", Amount: 20, Date: date},
		{ID: "v2", Name: "MONEY TRANSFER AUTHORIZED ON 05 26 VENMO Jose Faustino New York NY S386147009742040 CARD 9205", Category: "", Amount: 20, Date: date},
		{ID: "a1", Name: "AMAZON.COM*123ABC Amzn.com/bill WA", Category: "", Amount: 10, Date: date},
		{ID: "a2", Name: "AMZN Mktp US*2K7XYZ Seattle WA", Category: "", Amount: 12, Date: date},
		{ID: "a3", Name: "Amazon Prime*2K7XYZ 888-280-4331 WA", Category: "", Amount: 15, Date: date},
	}

	plan := BuildCategorizationPlan(expenses, nil)

	if plan.Scanned != 5 {
		t.Fatalf("Scanned = %d, want 5", plan.Scanned)
	}
	if len(plan.Groups) != 3 {
		t.Fatalf("len(Groups) = %d, want 3: %+v", len(plan.Groups), plan.Groups)
	}

	// Venmo group should contain both records.
	var venmo, amazon, prime *UncategorizedGroup
	for i := range plan.Groups {
		g := &plan.Groups[i]
		switch NormalizeExpenseNameForGrouping(g.Name) {
		case "venmo jose faustino new york ny":
			venmo = g
		case "amazon":
			amazon = g
		case "amazon prime":
			prime = g
		}
	}
	if venmo == nil || venmo.Count != 2 {
		t.Fatalf("venmo group = %+v, want count 2", venmo)
	}
	if amazon == nil || amazon.Count != 2 {
		t.Fatalf("amazon group = %+v, want count 2", amazon)
	}
	if prime == nil || prime.Count != 1 {
		t.Fatalf("amazon prime group = %+v, want count 1", prime)
	}
}

func TestBuildCategorizationPlan_LikeExpenseUsesNormalizedName(t *testing.T) {
	date := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	expenses := []Expense{
		{ID: "cat", Name: "AMAZON.COM*OLDREF Amzn.com/bill WA", Category: "Shopping", Amount: 5, Date: date},
		{ID: "uncat", Name: "AMZN Mktp US*NEWREF Seattle WA", Category: "", Amount: 7, Date: date},
	}

	plan := BuildCategorizationPlan(expenses, nil)

	if len(plan.Suggestions) != 1 {
		t.Fatalf("len(Suggestions) = %d, want 1", len(plan.Suggestions))
	}
	if plan.Suggestions[0].Category != "Shopping" {
		t.Fatalf("Category = %q, want Shopping", plan.Suggestions[0].Category)
	}
}
