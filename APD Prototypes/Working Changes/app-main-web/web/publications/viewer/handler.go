package viewer

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/publications"
	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
	"code.cdso.army.mil/ai2c/armypubs/app/web/productdownload"
	webpublications "code.cdso.army.mil/ai2c/armypubs/app/web/publications"
	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

// publication serves the reader at its default section. NewPageView selects the
// first navigable sidebar section when no explicit logical node is requested.
func (handler *handler) publication(
	writer http.ResponseWriter,
	request *http.Request,
) {
	handler.renderPublication(
		writer,
		request,
		models.PublicationID(request.PathValue("publicationID")),
		"",
	)
}

// node serves the reader with the requested stable logical node selected. The
// logical identifier, not a version-specific content-node ID, keeps links valid
// across compatible publication revisions.
func (handler *handler) node(
	writer http.ResponseWriter,
	request *http.Request,
) {
	handler.renderPublication(
		writer,
		request,
		models.PublicationID(request.PathValue("publicationID")),
		models.LogicalNodeID(request.PathValue("nodeID")),
	)
}

// legacyNode preserves existing section deep links while canonical links use
// /viewer/. It deliberately reuses node rather than redirecting so bookmarked
// URLs remain directly renderable and do not require client redirect handling.
func (handler *handler) legacyNode(
	writer http.ResponseWriter,
	request *http.Request,
) {
	handler.node(writer, request)
}

// renderPublication loads the current document, separates missing metadata from
// unavailable reader content, validates a requested logical node, and renders a
// fully derived view. This keeps the external HTTP contract stable while
// adapters may legitimately provide metadata-only publication records.
func (handler *handler) renderPublication(
	writer http.ResponseWriter,
	request *http.Request,
	publicationID models.PublicationID,
	currentNodeID models.LogicalNodeID,
) {
	item, err := handler.catalog.Get(
		request.Context(),
		models.CatalogItemKindPublication,
		string(publicationID),
	)
	if handler.writeCatalogError(writer, request, err) {
		return
	}

	publication, err := handler.content.Get(request.Context(), publicationID)
	if err != nil {
		if errors.Is(err, publications.ErrNotFound) {
			common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "Publication content unavailable", "This publication record is available, but its reader content has not been loaded. Return to the publication record or browse the publications collection.")
			return
		}
		if errors.Is(err, publications.ErrInvalidID) {
			http.Error(writer, "Bad Request", http.StatusBadRequest)
			return
		}
		handler.logger.ErrorContext(request.Context(), "load publication content", "request_id", requestcontext.RequestID(request.Context()), "error", err)
		common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Publication temporarily unavailable", "This publication cannot be displayed right now. Try again later or return to the publications collection.")
		return
	}
	if publication.Publication.ID != "" && publication.Publication.ID != publicationID {
		handler.logger.ErrorContext(request.Context(), "publication content ID mismatch", "request_id", requestcontext.RequestID(request.Context()), "catalog_id", publicationID, "content_id", publication.Publication.ID)
		common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Publication temporarily unavailable", "This publication cannot be displayed right now. Try again later or return to the publications collection.")
		return
	}
	publication.Publication = publicationFromCatalogItem(item)
	document, ok := publication.ExtractedDocument()
	if !ok {
		common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "Publication content unavailable", "This publication record is available, but its reader content has not been loaded. Return to the publication record or browse the publications collection.")
		return
	}

	if currentNodeID != "" && !containsNode(document.ContentNodes, currentNodeID) {
		common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "Page not found", "The requested publication section could not be found. Return to the publication record or browse the publications collection.")
		return
	}

	view, err := NewPageView(document, currentNodeID)
	if err != nil {
		handler.logger.ErrorContext(
			request.Context(),
			"build publication view",
			"request_id",
			requestcontext.RequestID(request.Context()),
			"publication_id",
			publicationID,
			"error",
			err,
		)
		common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Publication temporarily unavailable", "This publication cannot be displayed right now. Try again later or return to the publications collection.")
		return
	}
	if handler.pdfEnabled() {
		view.Publication = webpublications.EnableProductDownloads(view.Publication)
		view.Publication = webpublications.EnablePDFViewer(view.Publication)
	}

	common.RenderResponse(writer, request, handler.logger, Page(view), common.RenderOptions{Status: http.StatusOK, Renderer: "viewer.Page"})
}

// pdfEnabled reports whether both catalog resolution and object storage are
// wired for integrated PDF viewing.
func (handler *handler) pdfEnabled() bool {
	return handler.downloadResolver != nil && handler.downloadService != nil
}

// pdf serves the integrated PDF reader shell from publication metadata alone so
// metadata-only catalog records remain viewable when no extracted HTML exists.
func (handler *handler) pdf(writer http.ResponseWriter, request *http.Request) {
	if !handler.pdfEnabled() {
		http.NotFound(writer, request)
		return
	}
	item, err := handler.catalog.Get(request.Context(), models.CatalogItemKindPublication, request.PathValue("publicationID"))
	if handler.writeCatalogError(writer, request, err) {
		return
	}
	publication := publicationFromCatalogItem(item)
	publicationView := webpublications.EnablePDFViewer(webpublications.NewPublicationView(publication))
	if !publicationView.PDFViewerAvailable {
		common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "PDF viewer unavailable", "This publication does not have a PDF that can be opened in the integrated viewer. Use the available product link from the publication record.")
		return
	}
	productID := strings.TrimSpace(request.URL.Query().Get("product"))
	if productID != "" && !models.HasEligibleInlinePDF(item.Products, productID) {
		common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "PDF viewer unavailable", "The requested PDF product is not available for this publication.")
		return
	}
	publicationView = webpublications.EnableProductDownloads(publicationView)
	query := request.URL.Query()
	initialPage := parsePDFPageQuery(query.Get("page"))
	initialFind := parsePDFFindQuery(query.Get("find"))
	if productID != "" {
		publicationView.PDFProductID = productID
	}
	common.RenderResponse(writer, request, handler.logger, PDFPage(NewPDFPageView(publicationView, initialPage, initialFind)), common.RenderOptions{Status: http.StatusOK, Renderer: "viewer.PDFPage"})
}

// parsePDFPageQuery parses the `?page=` query parameter into a 1-based page
// number, defaulting invalid or non-positive values to 1. Upper-bound clamping
// happens client-side once pdf.js knows the document's page count.
func parsePDFPageQuery(raw string) int {
	page, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || page < 1 {
		return 1
	}
	return page
}

// parsePDFFindQuery normalizes the `?find=` query parameter by collapsing
// whitespace and capping the result to 200 Unicode code points (runes).
func parsePDFFindQuery(raw string) string {
	return navigation.NormalizePDFFindQuery(raw)
}

// pdfSource resolves an approved local PDF product through downloadResolver and
// streams it inline for pdf.js. Requests never supply raw storage blob keys,
// and generic Azure Blob `application/octet-stream` metadata is normalized to
// `application/pdf` for inline browser handling.
func (handler *handler) pdfSource(writer http.ResponseWriter, request *http.Request) {
	if !handler.pdfEnabled() {
		http.NotFound(writer, request)
		return
	}
	product, err := handler.downloadResolver.ResolvePublicationDownload(request.Context(), request.PathValue("publicationID"), "pdf", request.URL.Query().Get("product"))
	if err != nil {
		handler.writePDFSourceError(writer, request, err)
		return
	}
	file, err := handler.downloadService.Open(request.Context(), product)
	if err != nil {
		handler.writePDFSourceError(writer, request, err)
		return
	}
	defer file.Body.Close()
	if err := productdownload.WriteInlinePDF(writer, file); err != nil {
		handler.logger.ErrorContext(request.Context(), "stream publication PDF", "request_id", requestcontext.RequestID(request.Context()), "error", err)
	}
}

// writePDFSourceError translates download resolution and storage failures into
// stable HTTP status codes without exposing storage internals.
func (handler *handler) writePDFSourceError(writer http.ResponseWriter, request *http.Request, err error) {
	if errors.Is(err, download.ErrNotFound) {
		http.NotFound(writer, request)
		return
	}
	if errors.Is(err, download.ErrInvalid) {
		http.Error(writer, "Bad Request", http.StatusBadRequest)
		return
	}
	handler.logger.ErrorContext(request.Context(), "load publication PDF", "request_id", requestcontext.RequestID(request.Context()), "error", err)
	http.Error(writer, "PDF temporarily unavailable", http.StatusBadGateway)
}

// writeCatalogError translates catalog failures and reports whether it wrote a
// terminal response.
func (handler *handler) writeCatalogError(
	writer http.ResponseWriter,
	request *http.Request,
	err error,
) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, catalog.ErrNotFound) {
		common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "Page not found", "The requested publication record could not be found. Browse the publications collection to locate an available record.")
		return true
	}

	if errors.Is(err, catalog.ErrInvalidID) {
		http.Error(writer, "Bad Request", http.StatusBadRequest)
		return true
	}

	handler.logger.ErrorContext(
		request.Context(),
		"load publication for viewer",
		"request_id",
		requestcontext.RequestID(request.Context()),
		"error",
		err,
	)
	common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Publication temporarily unavailable", "This publication cannot be displayed right now. Try again later or return to the publications collection.")
	return true
}

func publicationFromCatalogItem(item models.CatalogItem) models.Publication {
	publication := models.Publication{
		ID:                    models.PublicationID(item.ID),
		PublicationNumber:     item.Number,
		PublicationType:       item.Type,
		Series:                item.Series,
		Title:                 item.Title,
		LifecycleStatus:       item.Status.LifecycleStatus(),
		Collection:            item.Collection,
		PIN:                   item.PIN,
		Proponent:             item.ProponentLabel,
		ProponentID:           item.ProponentID,
		Distribution:          item.Distribution,
		DistributionStatement: item.Distribution.Statement,
		Products:              append([]models.Product(nil), item.Products...),
		ViewerAvailable:       true,
	}
	if item.IssuedDate != nil {
		publication.IssueDate = *item.IssuedDate
	}
	if publication.DistributionStatement == "" {
		publication.DistributionStatement = item.RawDistribution
	}
	return publication
}

// containsNode reports whether the viewer renders the requested logical node.
func containsNode(
	nodes []models.ContentNode,
	id models.LogicalNodeID,
) bool {
	return slices.ContainsFunc(nodes, func(node models.ContentNode) bool {
		return node.LogicalID == id
	})
}
