package expense

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"expense-tracker-go/internal/database"
)

func newTestRepo(t *testing.T) *SQLiteRepository {
	t.Helper()

	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "expenses.db")
	db, err := database.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("database.Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("db.Close() error = %v", err)
		}
	})

	return NewSQLiteRepository(db)
}

func TestSQLiteRepository_CreateAndGetByID(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	incurred := time.Date(2026, 5, 10, 14, 30, 0, 0, time.UTC)
	created, err := repo.Create(ctx, Expense{
		AmountCents: 1250,
		Currency:    "USD",
		Category:    "food",
		Description: "Lunch",
		IncurredAt:  incurred,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.ID <= 0 {
		t.Fatalf("expected positive ID, got %d", created.ID)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Fatalf("expected non-zero timestamps, got created=%v updated=%v", created.CreatedAt, created.UpdatedAt)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if got.ID != created.ID {
		t.Errorf("ID = %d, want %d", got.ID, created.ID)
	}
	if got.AmountCents != 1250 {
		t.Errorf("AmountCents = %d, want 1250", got.AmountCents)
	}
	if got.Currency != "USD" {
		t.Errorf("Currency = %q, want USD", got.Currency)
	}
	if got.Category != "food" {
		t.Errorf("Category = %q, want food", got.Category)
	}
	if got.Description != "Lunch" {
		t.Errorf("Description = %q, want Lunch", got.Description)
	}
	if !got.IncurredAt.Equal(incurred) {
		t.Errorf("IncurredAt = %v, want %v", got.IncurredAt, incurred)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, created.CreatedAt)
	}
	if !got.UpdatedAt.Equal(created.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, created.UpdatedAt)
	}
}

func TestSQLiteRepository_ListFiltersAndPagination(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	seed := []Expense{
		{
			AmountCents: 500,
			Currency:    "USD",
			Category:    "food",
			Description: "Coffee",
			IncurredAt:  time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC),
		},
		{
			AmountCents: 2500,
			Currency:    "USD",
			Category:    "transport",
			Description: "Train ticket",
			IncurredAt:  time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
		},
		{
			AmountCents: 1800,
			Currency:    "EUR",
			Category:    "food",
			Description: "Dinner",
			IncurredAt:  time.Date(2026, 1, 20, 19, 0, 0, 0, time.UTC),
		},
		{
			AmountCents: 4200,
			Currency:    "USD",
			Category:    "food",
			Description: "Groceries",
			IncurredAt:  time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC),
		},
	}

	for _, e := range seed {
		if _, err := repo.Create(ctx, e); err != nil {
			t.Fatalf("seed Create() error = %v", err)
		}
	}

	// Category filter
	foodOnly, err := repo.List(ctx, ListFilter{Category: "food"})
	if err != nil {
		t.Fatalf("List(food) error = %v", err)
	}
	if len(foodOnly) != 3 {
		t.Fatalf("expected 3 food expenses, got %d", len(foodOnly))
	}
	// Ordered by incurred_at DESC
	if foodOnly[0].Description != "Groceries" || foodOnly[1].Description != "Dinner" || foodOnly[2].Description != "Coffee" {
		t.Fatalf("unexpected ordering: %+v", foodOnly)
	}

	// Date range filter (from + to)
	from := time.Date(2026, 1, 12, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 25, 23, 59, 59, 0, time.UTC)
	inRange, err := repo.List(ctx, ListFilter{From: &from, To: &to})
	if err != nil {
		t.Fatalf("List(from, to) error = %v", err)
	}
	if len(inRange) != 2 {
		t.Fatalf("expected 2 expenses in date range, got %d", len(inRange))
	}
	if inRange[0].Description != "Dinner" || inRange[1].Description != "Train ticket" {
		t.Fatalf("unexpected date range results: %+v", inRange)
	}

	// Combined category + from + to
	foodInRange, err := repo.List(ctx, ListFilter{Category: "food", From: &from, To: &to})
	if err != nil {
		t.Fatalf("List(category, from, to) error = %v", err)
	}
	if len(foodInRange) != 1 || foodInRange[0].Description != "Dinner" {
		t.Fatalf("expected only Dinner, got %+v", foodInRange)
	}

	// Limit + Offset pagination
	page, err := repo.List(ctx, ListFilter{Limit: 2, Offset: 1})
	if err != nil {
		t.Fatalf("List(limit, offset) error = %v", err)
	}
	if len(page) != 2 {
		t.Fatalf("expected 2 expenses on page, got %d", len(page))
	}
	if page[0].Description != "Dinner" || page[1].Description != "Train ticket" {
		t.Fatalf("unexpected paginated results: %+v", page)
	}

	// Empty match returns non-nil empty slice
	none, err := repo.List(ctx, ListFilter{Category: "nonexistent"})
	if err != nil {
		t.Fatalf("List(nonexistent) error = %v", err)
	}
	if none == nil || len(none) != 0 {
		t.Fatalf("expected non-nil empty slice, got %#v", none)
	}
}

func TestSQLiteRepository_UpdateChangesUpdatedAt(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	t1 := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	t2 := t1.Add(5 * time.Minute)
	currentTime := t1
	repo.now = func() time.Time { return currentTime }

	created, err := repo.Create(ctx, Expense{
		AmountCents: 1000,
		Currency:    "USD",
		Category:    "books",
		Description: "Go Programming",
		IncurredAt:  time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	currentTime = t2
	newIncurred := time.Date(2026, 3, 2, 11, 0, 0, 0, time.UTC)
	updated, err := repo.Update(ctx, Expense{
		ID:          created.ID,
		AmountCents: 2500,
		Currency:    "EUR",
		Category:    "education",
		Description: "Go Programming 2nd Ed",
		IncurredAt:  newIncurred,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if updated.AmountCents != 2500 || updated.Currency != "EUR" || updated.Category != "education" || updated.Description != "Go Programming 2nd Ed" {
		t.Fatalf("unexpected updated fields: %+v", updated)
	}
	if !updated.IncurredAt.Equal(newIncurred) {
		t.Errorf("IncurredAt = %v, want %v", updated.IncurredAt, newIncurred)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("CreatedAt changed: got %v, want %v", updated.CreatedAt, created.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Errorf("expected UpdatedAt (%v) to be after CreatedAt (%v)", updated.UpdatedAt, created.UpdatedAt)
	}
}

func TestSQLiteRepository_DeleteAndNotFound(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	created, err := repo.Create(ctx, Expense{
		AmountCents: 750,
		Currency:    "USD",
		Category:    "snacks",
		Description: "Pretzel",
		IncurredAt:  time.Date(2026, 4, 1, 15, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := repo.GetByID(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID after Delete error = %v, want ErrNotFound", err)
	}

	// Non-existent ID checks across GetByID, Update, Delete.
	const missingID int64 = 999999

	if _, err := repo.GetByID(ctx, missingID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID(missing) error = %v, want ErrNotFound", err)
	}
	if _, err := repo.Update(ctx, Expense{
		ID:          missingID,
		AmountCents: 100,
		Currency:    "USD",
		Category:    "misc",
		IncurredAt:  time.Now().UTC(),
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update(missing) error = %v, want ErrNotFound", err)
	}
	if err := repo.Delete(ctx, missingID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete(missing) error = %v, want ErrNotFound", err)
	}
}
