package agent

import (
	"log/slog"
	"net/http"

	domainagent "code.cdso.army.mil/ai2c/armypubs/app/internal/agent"
)

type handler struct {
	logger  *slog.Logger
	service *domainagent.Service
}

// RegisterRoutes registers the GET and POST /agent routes on mux.
// A nil service renders an unconfigured state rather than failing startup.
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger, service *domainagent.Service) {
	agentHandler := &handler{
		logger:  logger,
		service: service,
	}
	mux.HandleFunc("GET /agent", agentHandler.show)
	mux.HandleFunc("POST /agent", agentHandler.ask)
}
