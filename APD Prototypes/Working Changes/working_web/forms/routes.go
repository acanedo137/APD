package forms

import (
	"log/slog"
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
)

type handler struct {
	logger           *slog.Logger
	service          *catalog.Service
	downloadResolver download.Resolver
	downloadService  *download.Service
}

// DownloadDependencies contains optional product download dependencies.
type DownloadDependencies struct {
	Resolver download.Resolver
	Service  *download.Service
}

// RegisterRoutes registers the forms collection and canonical record routes on
// mux.
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger, service *catalog.Service, downloads ...DownloadDependencies) {
	var dependencies DownloadDependencies
	if len(downloads) > 0 {
		dependencies = downloads[0]
	}
	formsHandler := &handler{logger: logger, service: service, downloadResolver: dependencies.Resolver, downloadService: dependencies.Service}
	mux.HandleFunc("GET /forms", formsHandler.forms)
	mux.HandleFunc("GET /forms/{formID}", formsHandler.form)
	mux.HandleFunc("GET /forms/{formID}/download/{format}", formsHandler.download)
}
