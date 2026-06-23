package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// New builds and returns the chi router with all dashboard routes mounted.
// Fully implemented in Part 1 Task 9.
func New() http.Handler {
	return chi.NewRouter()
}
