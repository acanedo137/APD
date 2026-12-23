package browse

import (
	"errors"
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

func (handler *handler) detail(writer http.ResponseWriter, request *http.Request) {
	kind := models.CatalogItemKind(request.PathValue("kind"))
	item, err := handler.service.Get(request.Context(), kind, request.PathValue("id"))
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, catalog.ErrNotFound) || errors.Is(err, catalog.ErrInvalidID) {
			status = http.StatusNotFound
		} else {
			handler.logger.ErrorContext(request.Context(), "get Browse detail", "request_id", requestcontext.RequestID(request.Context()), "error", err)
		}
		http.Error(writer, http.StatusText(status), status)
		return
	}
	view := NewDetailView(item)
	if returnURL := common.BrowseReturnURL(request.URL.Query().Get("return")); returnURL != "" {
		view.DetailPath = withReturnURL(view.DetailPath, returnURL)
	}
	common.RenderResponse(writer, request, handler.logger, Detail(view), common.RenderOptions{Status: http.StatusOK, Renderer: "browse.Detail"})
}

func (handler *handler) browse(writer http.ResponseWriter, request *http.Request) {
	query, err := catalog.ParseQuery(request.URL.Query())
	if err != nil {
		handler.render(writer, request, http.StatusBadRequest, NewPageView(query, catalog.Page{Facets: catalog.CanonicalFacets()}, invalidQueryMessage(err)))
		return
	}
	page, err := handler.service.List(request.Context(), query)
	if err != nil {
		handler.logger.ErrorContext(request.Context(), "list Browse catalog", "request_id", requestcontext.RequestID(request.Context()), "error", err)
		handler.render(writer, request, http.StatusInternalServerError, NewPageView(query, catalog.Page{Facets: catalog.CanonicalFacets()}, "The publication catalog is temporarily unavailable."))
		return
	}
	handler.render(writer, request, http.StatusOK, NewPageView(query, page, ""))
}

func (handler *handler) render(writer http.ResponseWriter, request *http.Request, status int, view PageView) {
	fragment := Results(view.Results)
	fragmentRenderer := "browse.Results"
	if request.Header.Get("HX-Target") == "browse-workspace" {
		fragment = Workspace(view)
		fragmentRenderer = "browse.Workspace"
	}
	common.RenderHTMXOrPage(writer, request, handler.logger, common.HTMXRenderRequest{
		Status:           status,
		Page:             Page(view),
		PageRenderer:     "browse.Page",
		Fragment:         fragment,
		FragmentRenderer: fragmentRenderer,
	})
}
