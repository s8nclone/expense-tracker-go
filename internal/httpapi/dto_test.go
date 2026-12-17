package httpapi

import (
	"strings"
	"testing"
)

func int64Ptr(v int64) *int64 {
	return &v
}

func TestValidateExpenseFields(t *testing.T) {
	validTime := "2026-06-15T12:30:00Z"

	tests := []struct {
		name           string
		req            CreateExpenseRequest
		wantErrFields  []string
		wantCategory   string
		wantAmount     int64
		wantCurrency   string
	}{
		{
			name: "valid minimal payload",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(1),
				Currency:    "USD",
				Category:    "food",
				IncurredAt:  validTime,
			},
			wantCategory: "food",
			wantAmount:   1,
			wantCurrency: "USD",
		},
		{
			name: "valid boundary lengths and trimmed category",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(99999),
				Currency:    "EUR",
				Category:    "  " + strings.Repeat("a", 64) + "  ",
				Description: strings.Repeat("b", 500),
				IncurredAt:  "2026-06-15T14:30:00+02:00",
			},
			wantCategory: strings.Repeat("a", 64),
			wantAmount:   99999,
			wantCurrency: "EUR",
		},
		{
			name: "missing all required fields",
			req:  CreateExpenseRequest{},
			wantErrFields: []string{
				"amount_cents",
				"currency",
				"category",
				"incurred_at",
			},
		},
		{
			name: "zero amount_cents",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(0),
				Currency:    "USD",
				Category:    "food",
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"amount_cents"},
		},
		{
			name: "negative amount_cents",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(-500),
				Currency:    "USD",
				Category:    "food",
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"amount_cents"},
		},
		{
			name: "lowercase currency",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(100),
				Currency:    "usd",
				Category:    "food",
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"currency"},
		},
		{
			name: "currency too short",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(100),
				Currency:    "US",
				Category:    "food",
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"currency"},
		},
		{
			name: "currency too long",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(100),
				Currency:    "USDD",
				Category:    "food",
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"currency"},
		},
		{
			name: "currency with digits",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(100),
				Currency:    "U2D",
				Category:    "food",
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"currency"},
		},
		{
			name: "whitespace-only category",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(100),
				Currency:    "USD",
				Category:    "   \t ",
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"category"},
		},
		{
			name: "category exceeds 64 chars",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(100),
				Currency:    "USD",
				Category:    strings.Repeat("x", 65),
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"category"},
		},
		{
			name: "description exceeds 500 chars",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(100),
				Currency:    "USD",
				Category:    "food",
				Description: strings.Repeat("y", 501),
				IncurredAt:  validTime,
			},
			wantErrFields: []string{"description"},
		},
		{
			name: "invalid incurred_at format",
			req: CreateExpenseRequest{
				AmountCents: int64Ptr(100),
				Currency:    "USD",
				Category:    "food",
				IncurredAt:  "2026-06-15",
			},
			wantErrFields: []string{"incurred_at"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, fields := tc.req.Validate()

			if len(tc.wantErrFields) == 0 {
				if len(fields) != 0 {
					t.Fatalf("expected no validation errors, got %#v", fields)
				}
				if got.Category != tc.wantCategory {
					t.Errorf("Category = %q, want %q", got.Category, tc.wantCategory)
				}
				if got.AmountCents != tc.wantAmount {
					t.Errorf("AmountCents = %d, want %d", got.AmountCents, tc.wantAmount)
				}
				if got.Currency != tc.wantCurrency {
					t.Errorf("Currency = %q, want %q", got.Currency, tc.wantCurrency)
				}
				return
			}

			if len(fields) != len(tc.wantErrFields) {
				t.Fatalf("expected %d error fields (%v), got %#v", len(tc.wantErrFields), tc.wantErrFields, fields)
			}
			for _, f := range tc.wantErrFields {
				if fields[f] == "" {
					t.Errorf("expected validation error for field %q, got %#v", f, fields)
				}
			}
		})
	}
}
