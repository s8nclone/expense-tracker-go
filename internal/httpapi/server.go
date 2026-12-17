package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"expense-tracker-go/internal/expense"
)

// Server timeouts.
const (
	defaultReadHeaderTimeout = 5 * time.Second
	defaultReadTimeout       = 15 * time.Second
	defaultWriteTimeout      = 15 * time.Second
	defaultIdleTimeout       = 60 * time.Second
)

type healthResponse struct {
	Status string `json:"status"`
}

// NewHandler builds and returns the API http.Handler with all routes registered.
func NewHandler(repo expense.Repository, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, healthResponse{Status: "ok"}, logger)
	})

	if repo != nil {
		eh := &expenseHandler{
			repo:   repo,
			logger: logger,
		}
		mux.HandleFunc("POST /api/v1/expenses", eh.create)
		mux.HandleFunc("GET /api/v1/expenses", eh.list)
		mux.HandleFunc("GET /api/v1/expenses/{id}", eh.getByID)
		mux.HandleFunc("PUT /api/v1/expenses/{id}", eh.update)
		mux.HandleFunc("DELETE /api/v1/expenses/{id}", eh.delete)
	}

	return mux
}

// NewServer constructs an *http.Server with sensible production timeouts.
func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		ReadTimeout:       defaultReadTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
	}
}
