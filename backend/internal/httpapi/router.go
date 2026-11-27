package httpapi

import (
	"github.com/go-chi/chi/v5"
	"net/http"
)

func NewRouter(pinger Pinger) http.Handler {
	r := chi.NewRouter()
	r.Get("/health", Health(pinger))

	return r
}
