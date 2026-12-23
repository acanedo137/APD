package browse

import (
	"log/slog"
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
)

type handler struct {
	logger  *slog.Logger
	service *catalog.Service
}

// RegisterRoutes registers the mixed catalog Browse route on mux.
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger, service *catalog.Service) {
	browseHandler := &handler{logger: logger, service: service}
	mux.HandleFunc("GET /browse", browseHandler.browse)
	mux.HandleFunc("GET /browse/{kind}/{id}/detail", browseHandler.detail)
}
