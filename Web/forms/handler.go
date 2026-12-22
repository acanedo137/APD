package forms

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

// forms redirects the legacy collection route to canonical Browse.
func (handler *handler) forms(writer http.ResponseWriter, request *http.Request) {
	http.Redirect(writer, request, "/browse?kind=form", http.StatusPermanentRedirect)
}

func (handler *handler) download(writer http.ResponseWriter, request *http.Request) {
	if handler.downloadResolver == nil || handler.downloadService == nil {
		http.NotFound(writer, request)
		return
	}
	product, err := handler.downloadResolver.ResolveFormDownload(
		request.Context(),
		request.PathValue("formID"),
		request.PathValue("format"),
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
		handler.logger.ErrorContext(request.Context(), "audit event", "event_type", "form.download", "action", "stream", "outcome", "failure", "request_id", requestcontext.RequestID(request.Context()), "error", err)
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
	handler.logger.ErrorContext(request.Context(), "audit event", "event_type", "form.download", "action", "open", "outcome", "failure", "request_id", requestcontext.RequestID(request.Context()), "error", err)
	http.Error(writer, "Download temporarily unavailable", http.StatusBadGateway)
}

// form handles requests for a specific form, returning its detail view
func (handler *handler) form(writer http.ResponseWriter, request *http.Request) {
	item, err := handler.service.Get(request.Context(), models.CatalogItemKindForm, request.PathValue("formID"))
	if err != nil {
		if errors.Is(err, catalog.ErrNotFound) || errors.Is(err, catalog.ErrInvalidID) {
			common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "Form not found", "The requested form record could not be found. Browse the forms collection to locate an available record.")
			return
		}

		handler.logger.ErrorContext(request.Context(), "audit event", "event_type", "form.read", "action", "get", "outcome", "failure", "request_id", requestcontext.RequestID(request.Context()), "error", err)
		common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Forms temporarily unavailable", "This form record cannot be displayed right now. Try again later or return to the forms collection.")
		return
	}

	view := NewDetailView(formFromCatalogItem(item))
	view.BrowseReturnURL = common.BrowseReturnURL(request.URL.Query().Get("return"))
	if handler.downloadResolver != nil && handler.downloadService != nil {
		view = view.EnableProductDownloads()
	}
	common.RenderResponse(writer, request, handler.logger, Detail(view), common.RenderOptions{Status: http.StatusOK, Renderer: "forms.Detail"})
}

func formFromCatalogItem(item models.CatalogItem) models.Form {
	category, _ := models.LookupFormCategoryByFormType(item.Type)
	form := models.Form{
		ID:                    item.ID,
		Number:                item.Number,
		Title:                 item.Title,
		Status:                item.Status.Label(),
		Category:              category,
		PIN:                   item.PIN,
		Proponent:             item.ProponentLabel,
		DistributionStatement: item.Distribution.Statement,
		Products:              append([]models.Product(nil), item.Products...),
	}
	if item.IssuedDate != nil {
		form.FormDate = item.IssuedDate.Format("01/02/2006")
	}
	if form.DistributionStatement == "" {
		form.DistributionStatement = item.RawDistribution
	}
	return form
}
