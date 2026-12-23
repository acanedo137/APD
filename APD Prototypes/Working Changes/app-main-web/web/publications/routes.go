package publications

import (
	"log/slog"
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
)

type handler struct {
	logger           *slog.Logger
	catalogService   *catalog.Service
	downloadResolver download.Resolver
	downloadService  *download.Service
}

// DownloadDependencies contains optional product download dependencies.
type DownloadDependencies struct {
	Resolver download.Resolver
	Service  *download.Service
}

// RegisterRoutes registers the structured collection and canonical publication
// record routes. Document reader routes live in the viewer child package
func RegisterRoutes(
	mux *http.ServeMux,
	logger *slog.Logger,
	catalogService *catalog.Service,
	downloads ...DownloadDependencies,
) {
	var dependencies DownloadDependencies
	if len(downloads) > 0 {
		dependencies = downloads[0]
	}
	publicationsHandler := &handler{
		logger:           logger,
		catalogService:   catalogService,
		downloadResolver: dependencies.Resolver,
		downloadService:  dependencies.Service,
	}

	mux.HandleFunc("GET /publications", publicationsHandler.publications)
	mux.HandleFunc("GET /publications/{publicationID}", publicationsHandler.publication)
	mux.HandleFunc("GET /publications/{publicationID}/download/{format}", publicationsHandler.download)
}
