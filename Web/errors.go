package web

import (
	"net/http"

	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
)

// notFound renders the shared response for unmatched application routes.
func (app *App) notFound(writer http.ResponseWriter, request *http.Request) {
	common.RenderErrorPage(
		writer,
		request,
		app.logger,
		http.StatusNotFound,
		"Page not found",
		"The requested page could not be found. Check the address or return to the ArmyPubs home page.",
	)
}
