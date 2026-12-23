package home

import (
	"log/slog"
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/home"
)

type handler struct {
	logger  *slog.Logger
	service *home.Service
}

// RegisterRoutes registers the exact root route on mux. It uses the trailing
// slash pattern form so the home handler does not accidentally consume feature
// paths registered by sibling web packages.
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger, service *home.Service) {
	homeHandler := &handler{logger: logger, service: service}
	mux.HandleFunc("GET /{$}", homeHandler.home)
}
