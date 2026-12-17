package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"expense-tracker-go/internal/expense"
)

type memoryRepo struct {
	mu      sync.Mutex
	nextID  int64
	items   map[int64]expense.Expense
	lastFlt expense.ListFilter
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		nextID: 1,
		items:  make(map[int64]expense.Expense),
	}
}

func (m *memoryRepo) Create(_ context.Context, e expense.Expense) (expense.Expense, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC().Truncate(time.Second)
	e.ID = m.nextID
	m.nextID++
	e.CreatedAt = now
	e.UpdatedAt = now
	m.items[e.ID] = e
	return e, nil
}

func (m *memoryRepo) GetByID(_ context.Context, id int64) (expense.Expense, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	e, ok := m.items[id]
	if !ok {
		return expense.Expense{}, expense.ErrNotFound
	}
	return e, nil
}

func (m *memoryRepo) List(_ context.Context, filter expense.ListFilter) ([]expense.Expense, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.lastFlt = filter
	out := make([]expense.Expense, 0, len(m.items))
	for _, e := range m.items {
		if filter.Category != "" && e.Category != filter.Category {
			continue
		}
		if filter.From != nil && e.IncurredAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && e.IncurredAt.After(*filter.To) {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].IncurredAt.Equal(out[j].IncurredAt) {
			return out[i].IncurredAt.After(out[j].IncurredAt)
		}
		return out[i].ID > out[j].ID
	})
	if filter.Offset >= len(out) {
		return []expense.Expense{}, nil
	}
	out = out[filter.Offset:]
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (m *memoryRepo) Update(_ context.Context, e expense.Expense) (expense.Expense, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.items[e.ID]
	if !ok {
		return expense.Expense{}, expense.ErrNotFound
	}
	e.CreatedAt = existing.CreatedAt
	e.UpdatedAt = time.Now().UTC().Truncate(time.Second)
	m.items[e.ID] = e
	return e, nil
}

func (m *memoryRepo) Delete(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.items[id]; !ok {
		return expense.ErrNotFound
	}
	delete(m.items, id)
	return nil
}

func newTestHandler() (http.Handler, *memoryRepo) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := newMemoryRepo()
	return NewHandler(repo, logger), repo
}

func TestExpenseHandlers_CRUDLifecycle(t *testing.T) {
	handler, _ := newTestHandler()

	// POST /api/v1/expenses -> 201 Created
	createBody := `{"amount_cents":1599,"currency":"USD","category":"food","description":"Burrito","incurred_at":"2026-05-01T12:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", bytes.NewBufferString(createBody))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d; body=%s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var created ExpenseResponse
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode POST response: %v", err)
	}
	if created.ID != 1 || created.AmountCents != 1599 || created.Currency != "USD" || created.Category != "food" {
		t.Fatalf("unexpected created expense: %+v", created)
	}

	// GET /api/v1/expenses/1 -> 200 OK
	req = httptest.NewRequest(http.MethodGet, "/api/v1/expenses/1", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET by ID status = %d, want %d", rec.Code, http.StatusOK)
	}
	var fetched ExpenseResponse
	if err := json.NewDecoder(rec.Body).Decode(&fetched); err != nil {
		t.Fatalf("decode GET response: %v", err)
	}
	if fetched.ID != created.ID || fetched.Description != "Burrito" {
		t.Fatalf("unexpected fetched expense: %+v", fetched)
	}

	// GET /api/v1/expenses?category=food&limit=10&offset=0 -> 200 OK
	req = httptest.NewRequest(http.MethodGet, "/api/v1/expenses?category=food&limit=10&offset=0", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET list status = %d, want %d", rec.Code, http.StatusOK)
	}
	var listResp ListExpensesResponse
	if err := json.NewDecoder(rec.Body).Decode(&listResp); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listResp.Expenses) != 1 || listResp.Limit != 10 || listResp.Offset != 0 {
		t.Fatalf("unexpected list response: %+v", listResp)
	}

	// PUT /api/v1/expenses/1 -> 200 OK
	updateBody := `{"amount_cents":2100,"currency":"EUR","category":"dining","description":"Dinner","incurred_at":"2026-05-02T19:00:00Z"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/expenses/1", bytes.NewBufferString(updateBody))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var updated ExpenseResponse
	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatalf("decode PUT response: %v", err)
	}
	if updated.AmountCents != 2100 || updated.Currency != "EUR" || updated.Category != "dining" {
		t.Fatalf("unexpected updated expense: %+v", updated)
	}

	// DELETE /api/v1/expenses/1 -> 204 No Content
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/expenses/1", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected empty body for 204, got %q", rec.Body.String())
	}

	// GET after DELETE -> 404 Not Found
	req = httptest.NewRequest(http.MethodGet, "/api/v1/expenses/1", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET after DELETE status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestExpenseHandlers_InvalidPayloads(t *testing.T) {
	handler, _ := newTestHandler()

	tests := []struct {
		name         string
		body         string
		wantCode     string
		wantFieldKey string
	}{
		{
			name:     "malformed JSON",
			body:     `{"amount_cents": 100`,
			wantCode: "invalid_json",
		},
		{
			name:     "empty body",
			body:     ``,
			wantCode: "invalid_json",
		},
		{
			name:     "unknown field rejected",
			body:     `{"amount_cents":100,"currency":"USD","category":"food","incurred_at":"2026-05-01T12:00:00Z","extra":"nope"}`,
			wantCode: "invalid_json",
		},
		{
			name:     "trailing JSON rejected",
			body:     `{"amount_cents":100,"currency":"USD","category":"food","incurred_at":"2026-05-01T12:00:00Z"}{"a":1}`,
			wantCode: "invalid_json",
		},
		{
			name:         "missing required fields",
			body:         `{"description":"only desc"}`,
			wantCode:     "validation_error",
			wantFieldKey: "amount_cents",
		},
		{
			name:         "invalid amount_cents",
			body:         `{"amount_cents":0,"currency":"USD","category":"food","incurred_at":"2026-05-01T12:00:00Z"}`,
			wantCode:     "validation_error",
			wantFieldKey: "amount_cents",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", bytes.NewBufferString(tc.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}

			var env ErrorEnvelope
			if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
				t.Fatalf("decode error envelope: %v", err)
			}
			if env.Error.Code != tc.wantCode {
				t.Errorf("error.code = %q, want %q", env.Error.Code, tc.wantCode)
			}
			if tc.wantFieldKey != "" && env.Error.Fields[tc.wantFieldKey] == "" {
				t.Errorf("expected field error for %q, got %#v", tc.wantFieldKey, env.Error.Fields)
			}
		})
	}
}

func TestExpenseHandlers_InvalidQueryParams(t *testing.T) {
	handler, _ := newTestHandler()

	tests := []struct {
		name      string
		query     string
		wantField string
	}{
		{name: "invalid from", query: "from=not-a-date", wantField: "from"},
		{name: "invalid to", query: "to=2026-01-01", wantField: "to"},
		{name: "from after to", query: "from=2026-05-10T00:00:00Z&to=2026-05-01T00:00:00Z", wantField: "from"},
		{name: "negative limit", query: "limit=-5", wantField: "limit"},
		{name: "zero limit", query: "limit=0", wantField: "limit"},
		{name: "limit above max", query: "limit=101", wantField: "limit"},
		{name: "non-numeric limit", query: "limit=abc", wantField: "limit"},
		{name: "negative offset", query: "offset=-1", wantField: "offset"},
		{name: "non-numeric offset", query: "offset=xyz", wantField: "offset"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/expenses?"+tc.query, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}

			var env ErrorEnvelope
			if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
				t.Fatalf("decode error envelope: %v", err)
			}
			if env.Error.Code != "validation_error" {
				t.Errorf("error.code = %q, want validation_error", env.Error.Code)
			}
			if env.Error.Fields[tc.wantField] == "" {
				t.Errorf("expected field error for %q, got %#v", tc.wantField, env.Error.Fields)
			}
		})
	}
}

func TestExpenseHandlers_PathIDsAndNotFound(t *testing.T) {
	handler, _ := newTestHandler()

	validUpdate := `{"amount_cents":500,"currency":"USD","category":"food","incurred_at":"2026-05-01T12:00:00Z"}`

	invalidIDCases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/expenses/abc", ""},
		{http.MethodGet, "/api/v1/expenses/0", ""},
		{http.MethodGet, "/api/v1/expenses/-3", ""},
		{http.MethodPut, "/api/v1/expenses/abc", validUpdate},
		{http.MethodDelete, "/api/v1/expenses/notanumber", ""},
	}

	for _, tc := range invalidIDCases {
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s: status = %d, want %d", tc.method, tc.path, rec.Code, http.StatusBadRequest)
		}
		var env ErrorEnvelope
		if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
			t.Errorf("%s %s: decode error envelope: %v", tc.method, tc.path, err)
		}
		if env.Error.Code != "invalid_id" {
			t.Errorf("%s %s: error.code = %q, want invalid_id", tc.method, tc.path, env.Error.Code)
		}
	}

	notFoundCases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/expenses/999", ""},
		{http.MethodPut, "/api/v1/expenses/999", validUpdate},
		{http.MethodDelete, "/api/v1/expenses/999", ""},
	}

	for _, tc := range notFoundCases {
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s: status = %d, want %d", tc.method, tc.path, rec.Code, http.StatusNotFound)
		}
		var env ErrorEnvelope
		if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
			t.Errorf("%s %s: decode error envelope: %v", tc.method, tc.path, err)
		}
		if env.Error.Code != "not_found" {
			t.Errorf("%s %s: error.code = %q, want not_found", tc.method, tc.path, env.Error.Code)
		}
	}
}
