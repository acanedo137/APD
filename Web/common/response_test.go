package common

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestRenderResponseWritesHTMLStatusAndVary(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	RenderResponse(response, request, testLogger(), templ.Raw("<p>problem</p>"), RenderOptions{
		Status:   http.StatusBadRequest,
		Renderer: "test.Component",
		VaryHTMX: true,
	})

	if response.Code != http.StatusBadRequest || response.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Errorf("response = status %d, content type %q", response.Code, response.Header().Get("Content-Type"))
	}
	for _, header := range []string{"HX-Request", "HX-Target", "HX-Boosted", "HX-History-Restore-Request"} {
		if !strings.Contains(strings.Join(response.Header().Values("Vary"), ","), header) {
			t.Errorf("response does not vary by %s", header)
		}
	}
	if response.Body.String() != "<p>problem</p>" {
		t.Errorf("body = %q", response.Body.String())
	}
}

func TestRenderHTMXOrPage(t *testing.T) {
	for _, test := range []struct {
		name          string
		htmx, restore bool
		want          string
	}{
		{name: "normal", want: "<!doctype html>"},
		{name: "fragment", htmx: true, want: "<p>fragment</p>"},
		{name: "restore", htmx: true, restore: true, want: "<!doctype html>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.htmx {
				request.Header.Set("HX-Request", "true")
			}
			if test.restore {
				request.Header.Set("HX-History-Restore-Request", "true")
			}
			response := httptest.NewRecorder()
			RenderHTMXOrPage(response, request, testLogger(), HTMXRenderRequest{
				Status: http.StatusOK, Page: Page(PageOptions{}, templ.NopComponent), Fragment: templ.Raw("<p>fragment</p>"),
			})
			if !strings.HasPrefix(strings.ToLower(response.Body.String()), test.want) {
				t.Errorf("response does not start with %q", test.want)
			}
		})
	}
}

func TestRenderResponseHandlesRenderFailure(t *testing.T) {
	response := httptest.NewRecorder()
	RenderResponse(response, httptest.NewRequest(http.MethodGet, "/", nil), testLogger(), templ.ComponentFunc(func(context.Context, io.Writer) error {
		return errors.New("render failed")
	}), RenderOptions{Status: http.StatusOK, Renderer: "test.Failure"})

	if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), "Internal Server Error") {
		t.Errorf("response = status %d, body %q", response.Code, response.Body.String())
	}
}

func TestRenderErrorPageWritesSharedErrorDocument(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/missing", nil)
	RenderErrorPage(response, request, testLogger(), http.StatusNotFound, "Page not found", "The requested page could not be found.")

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	body := response.Body.String()
	for _, want := range []string{
		"Page not found | Army Publishing Directorate",
		"The requested page could not be found.",
		"Return to the ArmyPubs home page",
		`src="/static/js/theme.js"`,
		`data-theme-toggle`,
		`aria-label="Switch to light theme"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q", want)
		}
	}
}

func TestIsHTMXRequest(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("HX-Request", " TRUE ")
	if !IsHTMXRequest(request) {
		t.Error("IsHTMXRequest() = false, want true")
	}
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
