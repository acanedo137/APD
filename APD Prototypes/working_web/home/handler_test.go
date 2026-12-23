package home

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/home"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

type serviceStub struct {
	content models.HomeContent
	err     error
}

func (stub serviceStub) Home(context.Context) (models.HomeContent, error) {
	return stub.content, stub.err
}

func TestHomeRendersEmptyStatesAndEscapesContent(t *testing.T) {
	service := serviceStub{content: models.HomeContent{
		Notices: []models.HomeNotice{{Kind: "warning", Heading: "Notice", Body: `<script>alert("notice")</script>`}},
	}}
	handler := testHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	body := response.Body.String()
	for _, want := range []string{
		"&lt;script&gt;",
		`aria-current="page"`,
		`id="mobile-navigation"`,
		`data-mobile-navigation-open`,
		`data-mobile-navigation-close`,
		`src="/static/js/mobile-navigation.js"`,
		`src="/static/js/theme.js"`,
		`class="apd-gov-banner"`,
		`class="apd-topbar"`,
		`class="hp1-footer"`,
		`id="fb-dock"`,
		`src="/static/js/dismiss-notices.js"`,
		`data-theme-toggle`,
		`data-dismissible-notice`,
		`data-dismiss-notice`,
		`data-theme-lighter`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("homepage does not contain %q", want)
		}
	}
	if strings.Contains(body, `<script>alert("notice")</script>`) {
		t.Error("homepage rendered unescaped fixture content")
	}
	if strings.Contains(body, `id="main-search-slot"`) || strings.Contains(body, `id="apd-search-module"`) {
		t.Error("homepage rendered the interior-page standard search")
	}
}

func TestPageMapsNoticeKindsAndPreservesOrder(t *testing.T) {
	view := NewPageView(models.HomeContent{Notices: []models.HomeNotice{
		{Kind: "warning", Heading: "First warning", Body: "Warning body"},
		{Kind: "error", Heading: "Second error", Body: "Error body"},
		{Kind: "information", Heading: "Third information", Body: "Information body"},
	}})
	var output bytes.Buffer

	if err := Page(view).Render(context.Background(), &output); err != nil {
		t.Fatalf("Page().Render() returned an error: %v", err)
	}

	body := output.String()
	warning := strings.Index(body, "First warning")
	problem := strings.Index(body, "Second error")
	information := strings.Index(body, "Third information")
	if warning < 0 || problem < warning || information < problem {
		t.Errorf("notices are missing or out of order: warning=%d error=%d information=%d", warning, problem, information)
	}
	if strings.Count(body, `role="alert"`) < 2 || !strings.Contains(body, `role="status"`) {
		t.Error("notice roles do not distinguish urgent and informational messages")
	}
}

func TestHomeReturnsServerErrorWhenServiceFails(t *testing.T) {
	handler := testHandler(serviceStub{err: errors.New("fixture failure")})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if strings.Contains(response.Body.String(), "fixture failure") {
		t.Error("homepage exposed an internal service error")
	}
}

func TestPageRendersHomepageCollections(t *testing.T) {
	view := NewPageView(models.HomeContent{
		PublishingActions: []models.PublishingAction{
			{PublicationID: "fm-3-0", Number: "FM 3-0", Title: "Operations"},
		},
		TopForms: []models.Form{
			{ID: "da-form-4856", Number: "DA FORM 4856", Title: "Developmental Counseling Form"},
		},
		ResourceGroups: []models.HomeResourceGroup{
			{Title: "Publishing Templates", Links: []models.ResourceLink{{Label: "Army Regulation Template", URL: "/resources/publishing", CACRestricted: true}}},
		},
	})
	var output bytes.Buffer

	if err := Page(view).Render(context.Background(), &output); err != nil {
		t.Fatalf("Page().Render() returned an error: %v", err)
	}

	for _, want := range []string{
		"Find Army publications and forms",
		`aria-label="APD Army Publishing Directorate"`,
		`id="home-search-input-standard"`,
		`action="/search"`,
		`name="kind"`,
		`action="/agent"`,
		`name="question"`,
		`data-ask-toggle`,
		`src="/static/js/home-search.js"`,
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("rendered homepage does not contain %q", want)
		}
	}

	var sections bytes.Buffer
	if err := PublishingActions(view).Render(context.Background(), &sections); err != nil {
		t.Fatalf("PublishingActions().Render() returned an error: %v", err)
	}
	if err := TopForms(view).Render(context.Background(), &sections); err != nil {
		t.Fatalf("TopForms().Render() returned an error: %v", err)
	}
	for _, want := range []string{"FM 3-0", "DA FORM 4856"} {
		if !strings.Contains(sections.String(), want) {
			t.Errorf("rendered sections do not contain %q", want)
		}
	}
	if len(view.ResourceGroups) != 1 || view.ResourceGroups[0].HeadingID != "resource-group-1" {
		t.Errorf("ResourceGroups = %+v, want sanitized resource-group-1 heading ID", view.ResourceGroups)
	}
}

func testHandler(repository home.Repository) http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	RegisterRoutes(mux, logger, home.NewService(repository))
	return mux
}
