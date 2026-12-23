package officialdocs

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/officialdocs"
	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

type handler struct {
	logger           *slog.Logger
	service          *officialdocs.Service
	restrictedAccess bool
}

// RegisterRoutes registers strategic-document and guidance routes.
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger, service *officialdocs.Service, restrictedAccess bool) {
	handler := &handler{logger: logger, service: service, restrictedAccess: restrictedAccess}
	mux.HandleFunc("GET /strategic_documents", handler.collection)
	mux.HandleFunc("GET /strategic_documents/{documentID}", handler.detail)
	mux.HandleFunc("GET /resources/guidance", handler.guidance)
}

// guidance renders the filterable guidance collection. It preserves normalized
// query state in a validation response so the template can explain a bad
// recognized value without discarding the user's other selection.
func (handler *handler) guidance(writer http.ResponseWriter, request *http.Request) {
	query := parseGuidanceQuery(request)

	page, err := handler.service.SearchGuidance(request.Context(), query)
	if err != nil {
		if errors.Is(err, officialdocs.ErrInvalidQuery) {
			handler.render(writer, request, http.StatusBadRequest, GuidancePage(NewGuidancePageView(query, officialdocs.GuidancePage{}, handler.restrictedAccess, "Check the selected guidance category and proponent, then try again.")))
			return
		}
		handler.logger.ErrorContext(request.Context(), "audit event", "event_type", "official_docs.guidance", "action", "list", "outcome", "failure", "request_id", requestcontext.RequestID(request.Context()), "error", err)
		common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Guidance temporarily unavailable", "Official guidance cannot be displayed right now. Try again later.")
		return
	}

	handler.render(writer, request, http.StatusOK, GuidancePage(NewGuidancePageView(query, page, handler.restrictedAccess, "")))
}

func parseGuidanceQuery(request *http.Request) officialdocs.GuidanceQuery {
	query := officialdocs.GuidanceQuery{
		Category:  officialdocs.GuidanceCategory(strings.TrimSpace(request.URL.Query().Get("category"))),
		Proponent: strings.TrimSpace(request.URL.Query().Get("proponent")),
	}
	if query.Category == "" {
		query.Category = officialdocs.GuidanceAll
	}
	return query
}

func (handler *handler) collection(writer http.ResponseWriter, request *http.Request) {
	documents, err := handler.service.ListStrategicDocuments(request.Context())
	if err != nil {
		handler.logger.ErrorContext(request.Context(), "audit event", "event_type", "official_docs.strategic_document", "action", "list", "outcome", "failure", "request_id", requestcontext.RequestID(request.Context()), "error", err)
		common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Strategic documents temporarily unavailable", "Strategic documents cannot be displayed right now. Try again later.")
		return
	}
	handler.render(writer, request, http.StatusOK, StrategicDocuments(documents))
}

func (handler *handler) detail(writer http.ResponseWriter, request *http.Request) {
	document, err := handler.service.GetStrategicDocument(request.Context(), request.PathValue("documentID"))
	if err != nil {
		if errors.Is(err, officialdocs.ErrNotFound) {
			common.RenderErrorPage(writer, request, handler.logger, http.StatusNotFound, "Strategic document not found", "The requested strategic document could not be found. Browse the collection to locate an available record.")
			return
		}
		handler.logger.ErrorContext(request.Context(), "audit event", "event_type", "official_docs.strategic_document", "action", "get", "outcome", "failure", "request_id", requestcontext.RequestID(request.Context()), "error", err)
		common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Strategic documents temporarily unavailable", "This strategic document cannot be displayed right now. Try again later.")
		return
	}
	handler.render(writer, request, http.StatusOK, StrategicDocument(document))
}

func (handler *handler) render(writer http.ResponseWriter, request *http.Request, status int, component templ.Component) {
	common.RenderResponse(writer, request, handler.logger, component, common.RenderOptions{Status: status, Renderer: "officialdocs.Page"})
}
