package expense

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLiteRepository implements Repository backed by SQLite via database/sql.
type SQLiteRepository struct {
	db  *sql.DB
	now func() time.Time
}

// NewSQLiteRepository creates a new SQLiteRepository using the provided *sql.DB.
func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{
		db: db,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func (r *SQLiteRepository) Create(ctx context.Context, e Expense) (Expense, error) {
	now := r.now().UTC()
	incurredAt := e.IncurredAt.UTC().Truncate(time.Second)

	const query = `
INSERT INTO expenses (amount_cents, currency, category, description, incurred_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, amount_cents, currency, category, description, incurred_at, created_at, updated_at;
`
	row := r.db.QueryRowContext(
		ctx,
		query,
		e.AmountCents,
		e.Currency,
		e.Category,
		e.Description,
		incurredAt.Format(time.RFC3339),
		now.Format(time.RFC3339Nano),
		now.Format(time.RFC3339Nano),
	)

	created, err := scanExpense(row)
	if err != nil {
		return Expense{}, fmt.Errorf("create expense: %w", err)
	}
	return created, nil
}

func (r *SQLiteRepository) GetByID(ctx context.Context, id int64) (Expense, error) {
	const query = `
SELECT id, amount_cents, currency, category, description, incurred_at, created_at, updated_at
FROM expenses
WHERE id = ?;
`
	exp, err := scanExpense(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Expense{}, ErrNotFound
		}
		return Expense{}, fmt.Errorf("get expense %d: %w", id, err)
	}
	return exp, nil
}

func (r *SQLiteRepository) List(ctx context.Context, filter ListFilter) ([]Expense, error) {
	var (
		clauses []string
		args    []any
	)

	if filter.Category != "" {
		clauses = append(clauses, "category = ?")
		args = append(args, filter.Category)
	}
	if filter.From != nil {
		clauses = append(clauses, "incurred_at >= ?")
		args = append(args, filter.From.UTC().Truncate(time.Second).Format(time.RFC3339))
	}
	if filter.To != nil {
		clauses = append(clauses, "incurred_at <= ?")
		args = append(args, filter.To.UTC().Truncate(time.Second).Format(time.RFC3339))
	}

	var b strings.Builder
	b.WriteString("SELECT id, amount_cents, currency, category, description, incurred_at, created_at, updated_at FROM expenses")
	if len(clauses) > 0 {
		b.WriteString(" WHERE ")
		b.WriteString(strings.Join(clauses, " AND "))
	}
	b.WriteString(" ORDER BY incurred_at DESC, id DESC")

	if filter.Limit > 0 {
		b.WriteString(" LIMIT ?")
		args = append(args, filter.Limit)
		if filter.Offset > 0 {
			b.WriteString(" OFFSET ?")
			args = append(args, filter.Offset)
		}
	} else if filter.Offset > 0 {
		b.WriteString(" LIMIT -1 OFFSET ?")
		args = append(args, filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, b.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("list expenses: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	expenses := make([]Expense, 0)
	for rows.Next() {
		exp, err := scanExpense(rows)
		if err != nil {
			return nil, fmt.Errorf("scan expense: %w", err)
		}
		expenses = append(expenses, exp)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expenses: %w", err)
	}

	return expenses, nil
}

func (r *SQLiteRepository) Update(ctx context.Context, e Expense) (Expense, error) {
	now := r.now().UTC()
	incurredAt := e.IncurredAt.UTC().Truncate(time.Second)

	const query = `
UPDATE expenses
SET amount_cents = ?, currency = ?, category = ?, description = ?, incurred_at = ?, updated_at = ?
WHERE id = ?
RETURNING id, amount_cents, currency, category, description, incurred_at, created_at, updated_at;
`
	updated, err := scanExpense(r.db.QueryRowContext(
		ctx,
		query,
		e.AmountCents,
		e.Currency,
		e.Category,
		e.Description,
		incurredAt.Format(time.RFC3339),
		now.Format(time.RFC3339Nano),
		e.ID,
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Expense{}, ErrNotFound
		}
		return Expense{}, fmt.Errorf("update expense %d: %w", e.ID, err)
	}
	return updated, nil
}

func (r *SQLiteRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM expenses WHERE id = ?;", id)
	if err != nil {
		return fmt.Errorf("delete expense %d: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete expense %d rows affected: %w", id, err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanExpense(s scanner) (Expense, error) {
	var (
		e           Expense
		incurredRaw string
		createdRaw  string
		updatedRaw  string
	)
	if err := s.Scan(
		&e.ID,
		&e.AmountCents,
		&e.Currency,
		&e.Category,
		&e.Description,
		&incurredRaw,
		&createdRaw,
		&updatedRaw,
	); err != nil {
		return Expense{}, err
	}

	var err error
	if e.IncurredAt, err = time.Parse(time.RFC3339Nano, incurredRaw); err != nil {
		return Expense{}, fmt.Errorf("parse incurred_at %q: %w", incurredRaw, err)
	}
	if e.CreatedAt, err = time.Parse(time.RFC3339Nano, createdRaw); err != nil {
		return Expense{}, fmt.Errorf("parse created_at %q: %w", createdRaw, err)
	}
	if e.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedRaw); err != nil {
		return Expense{}, fmt.Errorf("parse updated_at %q: %w", updatedRaw, err)
	}

	return e, nil
}
