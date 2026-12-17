package httpapi

import (
	"strings"
	"time"
	"unicode/utf8"

	"expense-tracker-go/internal/expense"
)

const (
	maxCategoryLength    = 64
	maxDescriptionLength = 500
)

// CreateExpenseRequest is the JSON payload for POST /api/v1/expenses.
type CreateExpenseRequest struct {
	AmountCents *int64 `json:"amount_cents"`
	Currency    string `json:"currency"`
	Category    string `json:"category"`
	Description string `json:"description"`
	IncurredAt  string `json:"incurred_at"`
}

// UpdateExpenseRequest is the JSON payload for PUT /api/v1/expenses/{id}.
type UpdateExpenseRequest struct {
	AmountCents *int64 `json:"amount_cents"`
	Currency    string `json:"currency"`
	Category    string `json:"category"`
	Description string `json:"description"`
	IncurredAt  string `json:"incurred_at"`
}

// ExpenseResponse is the JSON representation of a single expense.
type ExpenseResponse struct {
	ID          int64  `json:"id"`
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
	Category    string `json:"category"`
	Description string `json:"description"`
	IncurredAt  string `json:"incurred_at"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ListExpensesResponse is the JSON response for GET /api/v1/expenses.
type ListExpensesResponse struct {
	Expenses []ExpenseResponse `json:"expenses"`
	Limit    int               `json:"limit"`
	Offset   int               `json:"offset"`
}

// Validate converts CreateExpenseRequest into a domain Expense or returns field-level errors.
func (r CreateExpenseRequest) Validate() (expense.Expense, map[string]string) {
	return validateExpenseFields(r.AmountCents, r.Currency, r.Category, r.Description, r.IncurredAt)
}

// Validate converts UpdateExpenseRequest into a domain Expense or returns field-level errors.
func (r UpdateExpenseRequest) Validate() (expense.Expense, map[string]string) {
	return validateExpenseFields(r.AmountCents, r.Currency, r.Category, r.Description, r.IncurredAt)
}

func validateExpenseFields(
	amountCents *int64,
	currency string,
	category string,
	description string,
	incurredAt string,
) (expense.Expense, map[string]string) {
	fields := make(map[string]string)

	var amount int64
	if amountCents == nil {
		fields["amount_cents"] = "is required"
	} else if *amountCents <= 0 {
		fields["amount_cents"] = "must be greater than 0"
	} else {
		amount = *amountCents
	}

	if currency == "" {
		fields["currency"] = "is required"
	} else if !isUppercaseISO3(currency) {
		fields["currency"] = "must be a 3-letter uppercase ISO code"
	}

	trimmedCategory := strings.TrimSpace(category)
	if trimmedCategory == "" {
		fields["category"] = "is required"
	} else if utf8.RuneCountInString(trimmedCategory) > maxCategoryLength {
		fields["category"] = "must be at most 64 characters"
	}

	if utf8.RuneCountInString(description) > maxDescriptionLength {
		fields["description"] = "must be at most 500 characters"
	}

	var parsedIncurredAt time.Time
	if strings.TrimSpace(incurredAt) == "" {
		fields["incurred_at"] = "is required"
	} else if t, err := time.Parse(time.RFC3339, incurredAt); err != nil {
		fields["incurred_at"] = "must be a valid RFC3339 timestamp"
	} else {
		parsedIncurredAt = t.UTC()
	}

	if len(fields) > 0 {
		return expense.Expense{}, fields
	}

	return expense.Expense{
		AmountCents: amount,
		Currency:    currency,
		Category:    trimmedCategory,
		Description: description,
		IncurredAt:  parsedIncurredAt,
	}, nil
}

func isUppercaseISO3(s string) bool {
	if len(s) != 3 {
		return false
	}
	for i := range 3 {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

func toExpenseResponse(e expense.Expense) ExpenseResponse {
	return ExpenseResponse{
		ID:          e.ID,
		AmountCents: e.AmountCents,
		Currency:    e.Currency,
		Category:    e.Category,
		Description: e.Description,
		IncurredAt:  e.IncurredAt.UTC().Format(time.RFC3339),
		CreatedAt:   e.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   e.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
