// Package search provides HTTP handlers and templates for full-text publication search.
package search

import (
	"log/slog"
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
	domainsearch "code.cdso.army.mil/ai2c/armypubs/app/internal/search"
)

// Dependencies supplies optional catalog and PDF-viewer capabilities used to link
// search results to publication records and open citations in the inline PDF pop-up.
type Dependencies struct {
	Catalog    *catalog.Service
	Resolver   download.Resolver
	PDFEnabled bool
}

type handler struct {
	logger     *slog.Logger
	service    *domainsearch.Service
	catalog    *catalog.Service
	resolver   download.Resolver
	pdfEnabled bool
}

// RegisterRoutes registers the publication search route on mux.
// A nil service renders an unconfigured state rather than failing startup.
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger, service *domainsearch.Service, deps Dependencies) {
	searchHandler := &handler{
		logger:     logger,
		service:    service,
		catalog:    deps.Catalog,
		resolver:   deps.Resolver,
		pdfEnabled: deps.PDFEnabled,
	}
	mux.HandleFunc("GET /search", searchHandler.search)
}
