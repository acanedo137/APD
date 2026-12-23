package publications

import (
	"errors"
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
	"code.cdso.army.mil/ai2c/armypubs/app/web/productdownload"
	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

// publications redirects the legacy collection route to canonical Browse.
func (handler *handler) publications(
	writer http.ResponseWriter,
	request *http.Request,
) {
	http.Redirect(writer, request, "/browse?kind=publication", http.StatusPermanentRedirect)
}

func (handler *handler) download(writer http.ResponseWriter, request *http.Request) {
	if handler.downloadResolver == nil || handler.downloadService == nil {
		http.NotFound(writer, request)
		return
	}
	format := request.PathValue("format")
	product, err := handler.downloadResolver.ResolvePublicationDownload(
		request.Context(),
		request.PathValue("publicationID"),
		format,
		request.URL.Query().Get("product"),
	)
	if err != nil {
		handler.renderDownloadError(writer, request, err)
		return
	}
	file, err := handler.downloadService.Open(request.Context(), product)
	if err != nil {
		handler.renderDownloadError(writer, request, err)
		return
	}
	defer file.Body.Close()
	if err := productdownload.Write(writer, file); err != nil {
		handler.logger.ErrorContext(request.Context(), "stream publication product", "request_id", requestcontext.RequestID(request.Context()), "error", err)
	}
}

func (handler *handler) renderDownloadError(writer http.ResponseWriter, request *http.Request, err error) {
	if errors.Is(err, download.ErrNotFound) {
		http.NotFound(writer, request)
		return
	}
	if errors.Is(err, download.ErrInvalid) {
		http.Error(writer, "Bad Request", http.StatusBadRequest)
		return
	}
	handler.logger.ErrorContext(request.Context(), "download publication product", "request_id", requestcontext.RequestID(request.Context()), "error", err)
	http.Error(writer, "Download temporarily unavailable", http.StatusBadGateway)
}

// publication serves the metadata record for publicationID.
func (handler *handler) publication(writer http.ResponseWriter, request *http.Request) {
	item, err := handler.catalogService.Get(
		request.Context(),
		models.CatalogItemKindPublication,
		request.PathValue("publicationID"),
	)
	if err != nil {
		handler.renderPublicationError(writer, request, err)
		return
	}

	view := NewDetailView(publicationFromCatalogItem(item))
	view.BrowseReturnURL = common.BrowseReturnURL(request.URL.Query().Get("return"))
	if handler.downloadResolver != nil && handler.downloadService != nil {
		view.Publication = EnableProductDownloads(EnablePDFViewer(view.Publication))
	}
	common.RenderResponse(
		writer,
		request,
		handler.logger,
		Detail(view),
		common.RenderOptions{Status: http.StatusOK, Renderer: "publications.Detail"},
	)
}

func (handler *handler) renderPublicationError(writer http.ResponseWriter, request *http.Request, err error) {
	if errors.Is(err, catalog.ErrNotFound) {
		common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "Page not found", "The requested publication record could not be found. Browse the publications collection to locate an available record.")
		return
	}
	if errors.Is(err, catalog.ErrInvalidID) {
		http.Error(writer, "Bad Request", http.StatusBadRequest)
		return
	}

	handler.logger.ErrorContext(
		request.Context(),
		"load publication record",
		"request_id",
		requestcontext.RequestID(request.Context()),
		"error",
		err,
	)
	common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Publication temporarily unavailable", "This publication cannot be displayed right now. Try again later or return to the publications collection.")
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
	}
	if item.IssuedDate != nil {
		publication.IssueDate = *item.IssuedDate
	}
	if publication.DistributionStatement == "" {
		publication.DistributionStatement = item.RawDistribution
	}
	return publication
}
