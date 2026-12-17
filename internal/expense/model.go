package expense

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned when a requested expense does not exist.
var ErrNotFound = errors.New("expense not found")

// Expense is the domain model for a personal expense record.
type Expense struct {
	ID          int64
	AmountCents int64
	Currency    string
	Category    string
	Description string
	IncurredAt  time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ListFilter specifies optional filtering and pagination parameters for List.
type ListFilter struct {
	Category string
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
}

// Repository defines persistence operations for expenses.
type Repository interface {
	Create(ctx context.Context, e Expense) (Expense, error)
	GetByID(ctx context.Context, id int64) (Expense, error)
	List(ctx context.Context, filter ListFilter) ([]Expense, error)
	Update(ctx context.Context, e Expense) (Expense, error)
	Delete(ctx context.Context, id int64) error
}
