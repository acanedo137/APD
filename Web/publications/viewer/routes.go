package viewer

import (
	"log/slog"
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/publications"
)

type handler struct {
	logger           *slog.Logger
	catalog          *catalog.Service
	content          *publications.ContentService
	downloadResolver download.Resolver
	downloadService  *download.Service
}

// PDFDependencies contains optional dependencies that enable integrated PDF
// viewing and inline PDF streaming. Both Resolver and Service must be non-nil
// to serve PDF viewer routes.
type PDFDependencies struct {
	// Resolver maps a publication ID and optional product ID to a catalog-approved
	// local PDF product.
	Resolver download.Resolver
	// Service opens the approved storage object for inline streaming.
	Service *download.Service
}

// RegisterRoutes registers canonical web-viewer, integrated PDF-viewer, inline
// PDF source, and deep-linked logical-node routes. When pdf is omitted or
// incomplete, integrated PDF routes respond with 404.
func RegisterRoutes(
	mux *http.ServeMux,
	logger *slog.Logger,
	catalogService *catalog.Service,
	contentService *publications.ContentService,
	pdf ...PDFDependencies,
) {
	var dependencies PDFDependencies
	if len(pdf) > 0 {
		dependencies = pdf[0]
	}
	viewerHandler := &handler{
		logger:           logger,
		catalog:          catalogService,
		content:          contentService,
		downloadResolver: dependencies.Resolver,
		downloadService:  dependencies.Service,
	}

	mux.HandleFunc("GET /publications/{publicationID}/viewer", viewerHandler.publication)
	mux.HandleFunc("GET /publications/{publicationID}/viewer/pdf", viewerHandler.pdf)
	mux.HandleFunc("GET /publications/{publicationID}/viewer/pdf/source", viewerHandler.pdfSource)
	mux.HandleFunc("GET /publications/{publicationID}/viewer/{nodeID}", viewerHandler.node)

	// TODO: Remove this route and update contract to keep it gone
	mux.HandleFunc("GET /publications/{publicationID}/{nodeID}", viewerHandler.legacyNode)
}
