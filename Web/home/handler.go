package home

import (
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
)

func (handler *handler) home(writer http.ResponseWriter, request *http.Request) {
	content, err := handler.service.Home(request.Context())
	if err != nil {
		handler.logger.ErrorContext(request.Context(), "load homepage", "error", err)
		common.RenderErrorPage(writer, request, handler.logger, http.StatusInternalServerError, "Homepage temporarily unavailable", "The ArmyPubs home page cannot be displayed right now. Please try again later.")
		return
	}

	common.RenderResponse(writer, request, handler.logger, Page(NewPageView(content)), common.RenderOptions{Status: http.StatusOK, Renderer: "home.Page"})
}
