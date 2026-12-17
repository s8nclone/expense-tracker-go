package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"expense-tracker-go/internal/expense"
)

const (
	defaultListLimit = 50
	maxListLimit     = 100
)

type expenseHandler struct {
	repo   expense.Repository
	logger *slog.Logger
}

func (h *expenseHandler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateExpenseRequest
	if err := decodeJSON(r, &req); err != nil {
		h.handleDecodeError(w, err)
		return
	}

	exp, fields := req.Validate()
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid request payload", fields, h.logger)
		return
	}

	created, err := h.repo.Create(r.Context(), exp)
	if err != nil {
		h.logger.Error("failed to create expense", slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil, h.logger)
		return
	}

	writeJSON(w, http.StatusCreated, toExpenseResponse(created), h.logger)
}

func (h *expenseHandler) list(w http.ResponseWriter, r *http.Request) {
	filter, fields := parseListFilter(r)
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid query parameters", fields, h.logger)
		return
	}

	expenses, err := h.repo.List(r.Context(), filter)
	if err != nil {
		h.logger.Error("failed to list expenses", slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil, h.logger)
		return
	}

	items := make([]ExpenseResponse, 0, len(expenses))
	for _, e := range expenses {
		items = append(items, toExpenseResponse(e))
	}

	writeJSON(w, http.StatusOK, ListExpensesResponse{
		Expenses: items,
		Limit:    filter.Limit,
		Offset:   filter.Offset,
	}, h.logger)
}

func (h *expenseHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parsePathID(w, r)
	if !ok {
		return
	}

	exp, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, expense.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "expense not found", nil, h.logger)
			return
		}
		h.logger.Error("failed to get expense", slog.Int64("id", id), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil, h.logger)
		return
	}

	writeJSON(w, http.StatusOK, toExpenseResponse(exp), h.logger)
}

func (h *expenseHandler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parsePathID(w, r)
	if !ok {
		return
	}

	var req UpdateExpenseRequest
	if err := decodeJSON(r, &req); err != nil {
		h.handleDecodeError(w, err)
		return
	}

	exp, fields := req.Validate()
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid request payload", fields, h.logger)
		return
	}
	exp.ID = id

	updated, err := h.repo.Update(r.Context(), exp)
	if err != nil {
		if errors.Is(err, expense.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "expense not found", nil, h.logger)
			return
		}
		h.logger.Error("failed to update expense", slog.Int64("id", id), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil, h.logger)
		return
	}

	writeJSON(w, http.StatusOK, toExpenseResponse(updated), h.logger)
}

func (h *expenseHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parsePathID(w, r)
	if !ok {
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, expense.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "expense not found", nil, h.logger)
			return
		}
		h.logger.Error("failed to delete expense", slog.Int64("id", id), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *expenseHandler) parsePathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.PathValue("id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_id", "expense id must be a positive integer", nil, h.logger)
		return 0, false
	}
	return id, true
}

func (h *expenseHandler) handleDecodeError(w http.ResponseWriter, err error) {
	if errors.Is(err, errBodyTooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "request body exceeds maximum allowed size", nil, h.logger)
		return
	}
	writeError(w, http.StatusBadRequest, "invalid_json", "malformed or invalid JSON request body", nil, h.logger)
}

func parseListFilter(r *http.Request) (expense.ListFilter, map[string]string) {
	q := r.URL.Query()
	fields := make(map[string]string)

	filter := expense.ListFilter{
		Category: strings.TrimSpace(q.Get("category")),
		Limit:    defaultListLimit,
		Offset:   0,
	}

	if rawFrom := strings.TrimSpace(q.Get("from")); rawFrom != "" {
		t, err := time.Parse(time.RFC3339, rawFrom)
		if err != nil {
			fields["from"] = "must be a valid RFC3339 timestamp"
		} else {
			utc := t.UTC()
			filter.From = &utc
		}
	}

	if rawTo := strings.TrimSpace(q.Get("to")); rawTo != "" {
		t, err := time.Parse(time.RFC3339, rawTo)
		if err != nil {
			fields["to"] = "must be a valid RFC3339 timestamp"
		} else {
			utc := t.UTC()
			filter.To = &utc
		}
	}

	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		fields["from"] = "must not be after to"
	}

	if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil || limit < 1 || limit > maxListLimit {
			fields["limit"] = "must be an integer between 1 and 100"
		} else {
			filter.Limit = limit
		}
	}

	if rawOffset := strings.TrimSpace(q.Get("offset")); rawOffset != "" {
		offset, err := strconv.Atoi(rawOffset)
		if err != nil || offset < 0 {
			fields["offset"] = "must be a non-negative integer"
		} else {
			filter.Offset = offset
		}
	}

	if len(fields) > 0 {
		return expense.ListFilter{}, fields
	}
	return filter, nil
}
