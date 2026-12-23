package common

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

// RenderOptions describes the HTTP metadata for one rendered HTML response.
type RenderOptions struct {
	Status   int
	Renderer string
	VaryHTMX bool
}

// HTMXRenderRequest describes the full-page and fragment components for one
// request that supports HTMX partial rendering.
type HTMXRenderRequest struct {
	Status           int
	Page             templ.Component
	PageRenderer     string
	Fragment         templ.Component
	FragmentRenderer string
}

// RenderResponse buffers and writes a templ component as an HTML response.
func RenderResponse(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, component templ.Component, options RenderOptions) {
	if options.VaryHTMX {
		writer.Header().Add("Vary", "HX-Request, HX-Target, HX-Boosted, HX-History-Restore-Request")
	}
	var rendered bytes.Buffer
	if err := component.Render(request.Context(), &rendered); err != nil {
		logger.ErrorContext(
			request.Context(),
			"render HTML response",
			"request_id", requestcontext.RequestID(request.Context()),
			"renderer", options.Renderer,
			"error", err,
		)
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.WriteHeader(options.Status)
	if _, err := rendered.WriteTo(writer); err != nil {
		logger.ErrorContext(
			request.Context(),
			"write HTML response",
			"request_id", requestcontext.RequestID(request.Context()),
			"renderer", options.Renderer,
			"error", err,
		)
	}
}

// RenderHTMXOrPage renders a fragment for HTMX requests and a complete page
// for ordinary browser requests and HTMX history restores.
func RenderHTMXOrPage(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, renderRequest HTMXRenderRequest) {
	component := renderRequest.Page
	renderer := renderRequest.PageRenderer
	if IsHTMXRequest(request) && !IsHTMXHistoryRestore(request) {
		component = renderRequest.Fragment
		renderer = renderRequest.FragmentRenderer
	}
	RenderResponse(writer, request, logger, component, RenderOptions{
		Status:   renderRequest.Status,
		Renderer: renderer,
		VaryHTMX: true,
	})
}

// RenderErrorPage renders the shared HTML error page using heading as both the
// document title prefix and primary page heading.
func RenderErrorPage(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, status int, heading string, message string) {
	RenderResponse(
		writer,
		request,
		logger,
		ErrorPage(heading+" | Army Publishing Directorate", heading, message),
		RenderOptions{Status: status, Renderer: "common.ErrorPage"},
	)
}

// IsHTMXRequest reports whether a request was issued by HTMX.
func IsHTMXRequest(request *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(request.Header.Get("HX-Request")), "true")
}

// IsHTMXHistoryRestore reports whether HTMX is restoring a page after a history cache miss.
func IsHTMXHistoryRestore(request *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(request.Header.Get("HX-History-Restore-Request")), "true")
}

// IsHTMXBoosted reports whether HTMX issued the request through a boosted link or form.
func IsHTMXBoosted(request *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(request.Header.Get("HX-Boosted")), "true")
}
