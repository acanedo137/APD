package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	domaincatalog "code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/embeddedcatalog"
	domainhome "code.cdso.army.mil/ai2c/armypubs/app/internal/home"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	domainofficialdocs "code.cdso.army.mil/ai2c/armypubs/app/internal/officialdocs"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/publications"
	domainresources "code.cdso.army.mil/ai2c/armypubs/app/internal/resources"
	publicationsearch "code.cdso.army.mil/ai2c/armypubs/app/internal/search"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
	"golang.org/x/net/html"
)

type publicationServiceStub struct {
	document models.PublicationDocument
	err      error
}

type homeServiceStub struct{}

type officialDocsServiceStub struct{}

type resourcesServiceStub struct{}

type catalogRepositoryStub struct {
	item models.CatalogItem
}

func (catalogRepositoryStub) List(context.Context, domaincatalog.Query, int) (domaincatalog.Page, error) {
	return domaincatalog.Page{}, nil
}

func (stub catalogRepositoryStub) GetItem(context.Context, models.CatalogItemKind, string) (models.CatalogItem, error) {
	if stub.item.ID == "" {
		return models.CatalogItem{}, domaincatalog.ErrNotFound
	}
	return stub.item, nil
}

func (resourcesServiceStub) ListResourcePages(context.Context) ([]models.ResourcePage, error) {
	return []models.ResourcePage{{Slug: "faq", Title: "Frequently Asked Questions", Sections: []models.ResourceSection{{Heading: "Help"}}}}, nil
}

func (resourcesServiceStub) GetResourcePage(_ context.Context, slug string) (models.ResourcePage, error) {
	switch slug {
	case "faq":
		return models.ResourcePage{Slug: "faq", Title: "Frequently Asked Questions", Sections: []models.ResourceSection{{Heading: "Help"}}}, nil
	case "releases/rss_help":
		return models.ResourcePage{Slug: slug, Title: "RSS Setup Instructions", Sections: []models.ResourceSection{{Heading: "Subscribe"}}}, nil
	default:
		return models.ResourcePage{}, domainresources.ErrNotFound
	}
}

func (resourcesServiceStub) ListReleases(context.Context) ([]models.Release, error) {
	return []models.Release{{ID: "2026-10-23", Title: "Publishing actions", Date: "2026-10-23", Actions: []models.ReleaseAction{{Group: "Administrative", Number: "AR 1-1"}}}}, nil
}

func (resourcesServiceStub) GetRelease(context.Context, string) (models.Release, error) {
	return models.Release{ID: "2026-10-23", Title: "Publishing actions", Date: "2026-10-23", Actions: []models.ReleaseAction{{Group: "Administrative", Number: "AR 1-1"}}}, nil
}

func (resourcesServiceStub) ListABCA(context.Context) ([]models.ABCAEntry, error) {
	return []models.ABCAEntry{{Term: "APD", Description: "Army Publishing Directorate"}}, nil
}

func (officialDocsServiceStub) ListStrategicDocuments(context.Context) ([]models.StrategicDocument, error) {
	return []models.StrategicDocument{{ID: "army-strategy", Number: "ARMY STRATEGY", Title: "The Army Strategy", Date: "2025-06-01", Organization: "HQDA", Status: "Current"}}, nil
}

func (officialDocsServiceStub) GetStrategicDocument(context.Context, string) (models.StrategicDocument, error) {
	return models.StrategicDocument{ID: "army-strategy", Number: "ARMY STRATEGY", Title: "The Army Strategy", Date: "2025-06-01", Organization: "HQDA", Status: "Current"}, nil
}

func (officialDocsServiceStub) ListGuidance(_ context.Context) ([]models.Guidance, error) {
	return nil, nil
}

func (homeServiceStub) Home(
	_ context.Context,
) (models.HomeContent, error) {
	return models.HomeContent{
		Notices: []models.HomeNotice{{Kind: "warning", Heading: "Homepage notice", Body: "Notice body"}},
		PublishingActions: []models.PublishingAction{
			{PublicationID: "fm-3-0", Number: "FM 3-0", Title: "Operations"},
		},
		TopForms: []models.Form{
			{ID: "da-form-4856", Number: "DA FORM 4856", Title: "Developmental Counseling Form"},
		},
	}, nil
}

func (stub *publicationServiceStub) Home(
	_ context.Context,
) (models.HomeContent, error) {
	return models.HomeContent{
		Notices: []models.HomeNotice{{Kind: "warning", Heading: "Homepage notice", Body: "Notice body"}},
		PublishingActions: []models.PublishingAction{
			{PublicationID: "fm-3-0", Number: "FM 3-0", Title: "Operations"},
		},
		TopForms: []models.Form{
			{ID: "da-form-4856", Number: "DA FORM 4856", Title: "Developmental Counseling Form"},
		},
	}, stub.err
}

func (stub *publicationServiceStub) GetContent(
	_ context.Context,
	_ models.PublicationID,
) (models.PublicationDocument, error) {
	return stub.document, stub.err
}

func TestFormDetailRouteTakesPrecedence(t *testing.T) {
	publicationsService := &publicationServiceStub{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	app, err := New(Config{
		Logger:                    logger,
		CatalogService:            domaincatalog.NewService(catalogRepositoryStub{item: models.CatalogItem{ID: "da-form-4856", Kind: models.CatalogItemKindForm, Number: "DA FORM 4856", Title: "Developmental Counseling Form", Status: models.CatalogStatusActive}}),
		HomeService:               domainhome.NewService(homeServiceStub{}),
		OfficialDocsService:       domainofficialdocs.NewService(officialDocsServiceStub{}),
		ResourcesService:          domainresources.NewService(resourcesServiceStub{}),
		PublicationContentService: publications.NewContentService(publicationsService),
	})
	if err != nil {
		t.Fatalf("New() returned an error: %v", err)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/forms/da-form-4856", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "Developmental Counseling Form") {
		t.Error("detail route did not render the form record")
	}
}

func TestHandlerCrossOriginProtection(t *testing.T) {
	var logOutput bytes.Buffer
	app := newTestApp(t, publications.NewContentService(&publicationServiceStub{}), "", slog.New(slog.NewJSONHandler(&logOutput, nil)))
	handler := app.Handler()

	tests := []struct {
		name       string
		fetchSite  string
		origin     string
		wantStatus int
	}{
		{
			name:       "same origin post",
			fetchSite:  "same-origin",
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:       "cross site post",
			fetchSite:  "cross-site",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "untrusted origin without fetch metadata",
			origin:     "https://untrusted.example.test",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "non-browser post without origin or fetch metadata",
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			logOutput.Reset()
			request := httptest.NewRequest(http.MethodPost, "https://armypubs.example.test/agent", nil)
			if test.fetchSite != "" {
				request.Header.Set("Sec-Fetch-Site", test.fetchSite)
			}
			if test.origin != "" {
				request.Header.Set("Origin", test.origin)
			}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if got := response.Header().Get(requestIDHeader); !validRequestID.MatchString(got) {
				t.Errorf("X-Request-ID = %q, want a valid request ID", got)
			}
			if got := response.Header().Get("Content-Security-Policy"); got == "" {
				t.Error("Content-Security-Policy header is missing")
			}

			var record map[string]any
			if err := json.Unmarshal(logOutput.Bytes(), &record); err != nil {
				t.Fatalf("decode access log: %v", err)
			}
			if record["status"] != float64(test.wantStatus) {
				t.Errorf("log status = %v, want %d", record["status"], test.wantStatus)
			}
			if requestID := response.Header().Get(requestIDHeader); record["request_id"] != requestID {
				t.Errorf("logged request ID = %v, want %q", record["request_id"], requestID)
			}
		})
	}
}

func TestOfficialDocumentRoutesTakePrecedence(t *testing.T) {
	handler, _ := testHandler(t)
	tests := []struct {
		path string
		want string
	}{
		{path: "/strategic_documents", want: "Strategic Documents"},
		{path: "/strategic_documents/army-strategy", want: "The Army Strategy"},
		{path: "/resources/guidance", want: "Principal Officials&#39; Guidance"},
	}
	for _, test := range tests {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), test.want) {
			t.Errorf("%s response = %d %q", test.path, response.Code, response.Body.String())
		}
	}
}

func TestDeferredIdentityAndAdministrationRoutesAreNotRegistered(t *testing.T) {
	handler, _ := testHandler(t)
	paths := []string{
		"/resources/favorites",
		"/resources/admin/banners",
		"/resources/admin/content",
		"/resources/admin/access",
		"/resources/admin/reports",
		"/resources/admin/audit",
	}

	for _, path := range paths {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, response.Code, http.StatusNotFound)
		}
	}
}

func TestDeferredResourceRoutesAreNotRegistered(t *testing.T) {
	handler, _ := testHandler(t)
	paths := []string{
		"/resources",
		"/resources/faq",
		"/resources/releases/2026-10-23",
		"/resources/releases/feed.xml",
		"/resources/abca.csv",
	}
	for _, path := range paths {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404 while resource routes are disabled", path, response.Code)
		}
	}
}

func TestHomeReturnsDedicatedLandingPage(t *testing.T) {
	handler, _ := testHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	body := response.Body.String()
	for _, want := range []string{
		"Army Publishing Directorate",
		"Homepage notice",
		"Find Army publications and forms",
		`action="/agent"`,
		`action="/search"`,
		`value="publication"`,
		`value="form"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("homepage does not contain %q", want)
		}
	}

}

func TestSearchResultLinksResolveToViewerRoutes(t *testing.T) {
	handler, _ := testHandler(t)

	tests := []struct {
		name string
		path string
		want []string
	}{
		{
			name: "publication detail",
			path: "/publications/fm-3-0",
			want: []string{"Record Details for FM 3-0", "Pub/Form Title"},
		},
		{
			name: "publication viewer",
			path: "/publications/fm-3-0/viewer",
			want: []string{"FM 3-0 — Operations", "Introduction", "Multidomain operations"},
		},
		{
			name: "matched node in context",
			path: "/publications/fm-3-0/introduction",
			want: []string{
				"Introduction",
				"Multidomain operations",
				`id="introduction" class="publication-node-current `,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}

			for _, want := range test.want {
				if !strings.Contains(response.Body.String(), want) {
					t.Errorf("response does not contain %q", want)
				}
			}
		})
	}
}

func TestEmbeddedSearchResultResolvesToCanonicalViewerNode(t *testing.T) {
	catalog, err := embeddedcatalog.New()
	if err != nil {
		t.Fatalf("embeddedcatalog.New() returned an error: %v", err)
	}
	searchService := publicationsearch.NewService(catalog)
	publicationsService := publications.NewContentService(catalog)
	handler := newHandler(t, publicationsService)

	page, err := searchService.Search(context.Background(), publicationsearch.Query{Text: "multiple domains", Match: publicationsearch.MatchPartial, Sort: publicationsearch.SortRelevance, Page: 1})
	if err != nil {
		t.Fatalf("Search() returned an error: %v", err)
	}
	results := page.Items
	if len(results) != 1 || results[0].MatchedNodeID == "" {
		t.Fatalf("search results = %#v, want one matched content node", results)
	}

	path := navigation.ContentNodePath(
		results[0].PublicationID,
		results[0].MatchedNodeID,
	)
	request := httptest.NewRequest(http.MethodGet, path, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("viewer status = %d, want %d", response.Code, http.StatusOK)
	}
	wantCurrentNode := `id="` + string(results[0].MatchedNodeID) +
		`" class="publication-node-current `
	if !strings.Contains(response.Body.String(), wantCurrentNode) {
		t.Errorf("viewer response does not mark %q current", results[0].MatchedNodeID)
	}
}

func TestEmbeddedPublicationRendersAR2550ListMarkers(t *testing.T) {
	catalog, err := embeddedcatalog.New()
	if err != nil {
		t.Fatalf("embeddedcatalog.New() returned an error: %v", err)
	}
	handler := newHandler(t, publications.NewContentService(catalog))

	request := httptest.NewRequest(
		http.MethodGet,
		"/publications/fm-3-0/para-1-18",
		nil,
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	for _, want := range []string{
		`<ol id="para-1-18-list"`,
		`<span class="publication-list-marker">a.</span>`,
		`<span class="publication-list-marker">i.</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered publication does not contain %q", want)
		}
	}
	if strings.Contains(body, `<ul id="para-1-18-list"`) {
		t.Error("AR 25-50 list rendered with a browser bullet list")
	}
}

func TestEmbeddedPublicationDoesNotUsePrintedContentsAsSidebarSections(t *testing.T) {
	catalog, err := embeddedcatalog.New()
	if err != nil {
		t.Fatalf("embeddedcatalog.New() returned an error: %v", err)
	}
	handler := newHandler(t, publications.NewContentService(catalog))

	request := httptest.NewRequest(http.MethodGet, "/publications/fm-3-0/viewer", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if !strings.Contains(body, `id="table-of-contents" class="publication-node publication-table-of-contents"`) {
		t.Error("printed table of contents is missing from publication content")
	}
	if strings.Contains(body, `data-sidebar-section-id="table-of-contents"`) ||
		strings.Contains(body, `data-sidebar-section-id="section-generating-and-applying-combat-power-25"`) {
		t.Error("printed table-of-contents chunks appear as application sidebar sections")
	}
}

func TestHealthEndpoints(t *testing.T) {
	handler, _ := testHandler(t)

	for _, path := range []string{
		"/healthz",
		"/livez",
		"/readyz",
	} {
		t.Run(path, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodGet,
				path,
				nil,
			)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Errorf(
					"status = %d, want %d",
					response.Code,
					http.StatusOK,
				)
			}

			if response.Body.String() != "ok\n" {
				t.Errorf(
					"body = %q, want %q",
					response.Body.String(),
					"ok\n",
				)
			}
		})
	}
}

func TestStaticCSSIsServed(t *testing.T) {
	handler, _ := testHandler(t)

	request := httptest.NewRequest(
		http.MethodGet,
		"/static/css/site.css",
		nil,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"status = %d, want %d",
			response.Code,
			http.StatusOK,
		)
	}

	if !strings.Contains(
		response.Header().Get("Content-Type"),
		"text/css",
	) {
		t.Errorf(
			"Content-Type = %q, want CSS",
			response.Header().Get("Content-Type"),
		)
	}
}

func TestStaticFontIsServed(t *testing.T) {
	handler, _ := testHandler(t)

	request := httptest.NewRequest(
		http.MethodGet,
		"/static/fonts/G.I.-400.woff2",
		nil,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Header().Get("Content-Type"), "font/woff2") {
		t.Errorf(
			"Content-Type = %q, want WOFF2 font",
			response.Header().Get("Content-Type"),
		)
	}
	if response.Body.Len() == 0 {
		t.Error("font response body is empty")
	}
}

func TestPublicationFigureImageIsServed(t *testing.T) {
	handler, _ := testHandler(t)

	request := httptest.NewRequest(
		http.MethodGet,
		"/static/images/publications/ar-670-1/figure-3-1.png",
		nil,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Header().Get("Content-Type"), "image/png") {
		t.Errorf("Content-Type = %q, want PNG", response.Header().Get("Content-Type"))
	}
	if response.Body.Len() == 0 {
		t.Error("figure response body is empty")
	}
}

func TestSharedBrandAssetsAreServed(t *testing.T) {
	handler, _ := testHandler(t)

	tests := []struct {
		path        string
		contentType string
	}{
		{path: "/static/images/brand/apd-banner.png", contentType: "image/png"},
		{path: "/static/images/brand/apd-banner-mobile.png", contentType: "image/png"},
		{path: "/static/images/brand/cio-seal.svg", contentType: "image/svg+xml"},
		{path: "/static/images/brand/favicon.png", contentType: "image/png"},
		{path: "/static/fonts/source-sans-pro/regular.woff2", contentType: "font/woff2"},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			if !strings.Contains(response.Header().Get("Content-Type"), test.contentType) {
				t.Errorf("Content-Type = %q, want %q", response.Header().Get("Content-Type"), test.contentType)
			}
			if response.Body.Len() == 0 {
				t.Error("asset response body is empty")
			}
		})
	}
}

func TestViewerSidebarJavaScriptIsServed(t *testing.T) {
	handler, _ := testHandler(t)

	request := httptest.NewRequest(
		http.MethodGet,
		"/static/js/viewer-sidebar.js",
		nil,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"status = %d, want %d",
			response.Code,
			http.StatusOK,
		)
	}

	if !strings.Contains(
		response.Header().Get("Content-Type"),
		"javascript",
	) {
		t.Errorf(
			"Content-Type = %q, want JavaScript",
			response.Header().Get("Content-Type"),
		)
	}
}

func TestPDFViewerAssetsAreServed(t *testing.T) {
	handler, _ := testHandler(t)
	tests := []struct {
		path        string
		contentType string
		contains    string
	}{
		{path: "/static/js/pdf-viewer.js", contentType: "text/javascript", contains: "getOutline"},
		{path: "/static/js/pdf-viewer-state.js", contentType: "text/javascript", contains: "formatFindState"},
		{path: "/static/vendor/pdfjs/pdf.min.mjs", contentType: "text/javascript", contains: "globalThis.pdfjsLib"},
		{path: "/static/vendor/pdfjs/pdf.worker.min.mjs", contentType: "text/javascript", contains: "WorkerMessageHandler"},
		{path: "/static/vendor/pdfjs/pdf_viewer.mjs", contentType: "text/javascript", contains: "PDFFindController"},
		{path: "/static/vendor/pdfjs/LICENSE", contentType: "text/plain", contains: "Apache License"},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", response.Code)
			}
			if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, test.contentType) {
				t.Errorf("Content-Type = %q, want prefix %q", got, test.contentType)
			}
			if !strings.Contains(response.Body.String(), test.contains) {
				t.Errorf("body does not contain %q", test.contains)
			}
		})
	}
}

func TestMobileNavigationJavaScriptIsServed(t *testing.T) {
	handler, _ := testHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/static/js/mobile-navigation.js", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Header().Get("Content-Type"), "javascript") {
		t.Errorf("Content-Type = %q, want JavaScript", response.Header().Get("Content-Type"))
	}
}

func TestPrintRecordJavaScriptIsServed(t *testing.T) {
	handler, _ := testHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/static/js/print-record.js", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Header().Get("Content-Type"), "javascript") {
		t.Errorf("Content-Type = %q, want JavaScript", response.Header().Get("Content-Type"))
	}
}

func TestAgentFormJavaScriptIsServed(t *testing.T) {
	handler, _ := testHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/static/js/agent-form.js", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Header().Get("Content-Type"), "javascript") {
		t.Errorf("Content-Type = %q, want JavaScript", response.Header().Get("Content-Type"))
	}
}

func TestUnsupportedMethodReturnsMethodNotAllowed(t *testing.T) {
	handler, _ := testHandler(t)

	request := httptest.NewRequest(
		http.MethodPost,
		"/publications",
		nil,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"status = %d, want %d",
			response.Code,
			http.StatusMethodNotAllowed,
		)
	}
}

func TestUnknownRouteReturnsNotFound(t *testing.T) {
	handler, _ := testHandler(t)

	request := httptest.NewRequest(
		http.MethodGet,
		"/does-not-exist",
		nil,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf(
			"status = %d, want %d",
			response.Code,
			http.StatusNotFound,
		)
	}

	body := response.Body.String()
	for _, want := range []string{
		"<!doctype html>",
		"Page not found",
		"Army Publishing Directorate",
		"Return to the ArmyPubs home page",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("not-found response does not contain %q", want)
		}
	}
}

func testHandler(
	t *testing.T,
) (http.Handler, *publicationServiceStub) {
	t.Helper()

	service := &publicationServiceStub{
		document: models.PublicationDocument{
			Publication: models.Publication{
				ID:                "fm-3-0",
				PublicationNumber: "FM 3-0",
				Title:             "Operations",
				Category:          "Field Manual",
				Summary:           "Army forces conduct operations.",
				ViewerAvailable:   true,
				Products: []models.Product{{
					Label:     "Download PDF",
					Format:    "PDF",
					URL:       "https://example.test/download",
					Available: true,
				}},
			},
			Version: models.PublicationVersion{
				ID: "fm-3-0@2025-03-21",
			},
			ContentNodes: []models.ContentNode{
				{
					ID:             "fm-3-0@2025-03-21/introduction",
					LogicalID:      "introduction",
					Kind:           models.NodeKindChapter,
					Sequence:       1,
					Title:          "Introduction",
					SourceText:     "FM 3-0 describes operations.",
					NormalizedText: "FM 3-0 describes operations.",
				},
				{
					ID:             "fm-3-0@2025-03-21/multidomain-operations",
					LogicalID:      "multidomain-operations",
					Kind:           models.NodeKindParagraph,
					Sequence:       2,
					Title:          "Multidomain operations",
					SourceText:     "Army forces employ capabilities across multiple domains.",
					NormalizedText: "Army forces employ capabilities across multiple domains.",
				},
			},
		},
	}

	return newTestHandler(t, service), service
}

func newTestHandler(
	t *testing.T,
	service publications.ContentRepository,
) http.Handler {
	t.Helper()
	return newHandler(t, publications.NewContentService(service))
}

func newHandler(
	t *testing.T,
	publicationsService *publications.ContentService,
) http.Handler {
	return newHandlerWithGTM(t, publicationsService, "")
}

func newHandlerWithGTM(
	t *testing.T,
	publicationsService *publications.ContentService,
	gtmContainerID string,
) http.Handler {
	t.Helper()
	return newTestApp(t, publicationsService, gtmContainerID, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
}

func newTestApp(t *testing.T, publicationsService *publications.ContentService, gtmContainerID string, logger *slog.Logger) *App {
	t.Helper()

	content, contentErr := publicationsService.Get(context.Background(), "fm-3-0")
	var item models.CatalogItem
	if contentErr == nil {
		item = models.CatalogItem{ID: string(content.Publication.ID), Kind: models.CatalogItemKindPublication, Number: content.Publication.PublicationNumber, Title: content.Publication.Title, Status: models.CatalogStatusActive, Products: content.Publication.Products}
	}
	app, err := New(Config{
		Logger:                    logger,
		CatalogService:            domaincatalog.NewService(catalogRepositoryStub{item: item}),
		HomeService:               domainhome.NewService(homeServiceStub{}),
		OfficialDocsService:       domainofficialdocs.NewService(officialDocsServiceStub{}),
		ResourcesService:          domainresources.NewService(resourcesServiceStub{}),
		PublicationContentService: publicationsService,
		GTMContainerID:            gtmContainerID,
		CatalogNavigation:         true,
	})
	if err != nil {
		t.Fatalf("New() returned an error: %v", err)
	}

	return app
}

func TestConfiguredGoogleTagManagerResponses(t *testing.T) {
	publicationsService := publications.NewContentService(&publicationServiceStub{})
	handler := newHandlerWithGTM(t, publicationsService, "GTM-TEST1234")

	for _, path := range []string{"/", "/missing"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		body := response.Body.String()
		if !strings.Contains(body, `/static/js/google-tag-manager.js`) || !strings.Contains(body, `data-container-id="GTM-TEST1234"`) {
			t.Errorf("GET %s did not include configured Google Tag Manager markup", path)
		}
	}

	disabledResponse := httptest.NewRecorder()
	newHandlerWithGTM(t, publicationsService, "").ServeHTTP(
		disabledResponse,
		httptest.NewRequest(http.MethodGet, "/", nil),
	)
	if strings.Contains(disabledResponse.Body.String(), "google-tag-manager") {
		t.Error("GET / included Google Tag Manager markup when it was not configured")
	}

	healthResponse := httptest.NewRecorder()
	handler.ServeHTTP(healthResponse, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if strings.Contains(healthResponse.Body.String(), "google-tag-manager") {
		t.Error("health response included Google Tag Manager markup")
	}

	assetResponse := httptest.NewRecorder()
	handler.ServeHTTP(assetResponse, httptest.NewRequest(http.MethodGet, "/static/js/google-tag-manager.js", nil))
	if assetResponse.Code != http.StatusOK || !strings.Contains(assetResponse.Body.String(), "www.googletagmanager.com/gtm.js") {
		t.Errorf("GTM bootstrap response = status %d, body %q", assetResponse.Code, assetResponse.Body.String())
	}
}

func TestNewRejectsInvalidGoogleTagManagerContainerID(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	_, err := New(Config{
		Logger:                    logger,
		CatalogService:            domaincatalog.NewService(catalogRepositoryStub{}),
		HomeService:               domainhome.NewService(homeServiceStub{}),
		OfficialDocsService:       domainofficialdocs.NewService(officialDocsServiceStub{}),
		ResourcesService:          domainresources.NewService(resourcesServiceStub{}),
		PublicationContentService: publications.NewContentService(&publicationServiceStub{}),
		GTMContainerID:            "invalid",
	})
	if err == nil {
		t.Fatal("New() returned no error for an invalid GTM container ID")
	}
}

func TestApplicationResponsesIncludeSecurityHeaders(t *testing.T) {
	handler, _ := testHandler(t)

	request := httptest.NewRequest(
		http.MethodGet,
		"/",
		nil,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("response is missing X-Content-Type-Options")
	}

	if response.Header().Get("X-Request-ID") == "" {
		t.Error("response is missing X-Request-ID")
	}

	if response.Header().Get("Cache-Control") != "no-store" {
		t.Errorf(
			"Cache-Control = %q, want no-store",
			response.Header().Get("Cache-Control"),
		)
	}
}

func TestPublicResponsesDoNotSetCookies(t *testing.T) {
	handler, _ := testHandler(t)
	for _, path := range []string{"/", "/forms", "/publications", "/resources"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if cookies := response.Header().Values("Set-Cookie"); len(cookies) != 0 {
			t.Errorf("GET %s set cookies %q", path, cookies)
		}
	}
}

func TestLegacyServerFilesAreNotServed(t *testing.T) {
	handler, _ := testHandler(t)
	for _, path := range []string{
		"/Web.config",
		"/Global.asax",
		"/default.aspx.cs",
		"/static/Web.config",
		"/static/example.cs",
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, response.Code, http.StatusNotFound)
		}
	}
}

func TestEmbeddedSiteInternalLinksAndAssetsResolve(t *testing.T) {
	catalog, err := embeddedcatalog.New()
	if err != nil {
		t.Fatalf("embeddedcatalog.New() returned an error: %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	app, err := New(Config{
		Logger:                    logger,
		CatalogService:            domaincatalog.NewService(catalog),
		HomeService:               domainhome.NewService(catalog),
		OfficialDocsService:       domainofficialdocs.NewService(catalog),
		ResourcesService:          domainresources.NewService(catalog),
		PublicationContentService: publications.NewContentService(catalog),
	})
	if err != nil {
		t.Fatalf("New() returned an error: %v", err)
	}

	handler := app.Handler()
	queue := []string{"/"}
	deferredPaths := map[string]bool{
		"/resources/privacy":        true,
		"/resources/strategic_plan": true,
		"/resources/contact":        true,
		"/resources/site_map":       true,
	}
	visited := make(map[string]bool)
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		if deferredPaths[path] {
			continue
		}
		if visited[path] {
			continue
		}
		visited[path] = true

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code == http.StatusPermanentRedirect && (path == "/forms" || path == "/publications") {
			queue = append(queue, response.Header().Get("Location"))
			continue
		}
		if response.Code < http.StatusOK || response.Code >= http.StatusMultipleChoices {
			t.Errorf("GET %s status = %d, want 2xx", path, response.Code)
			continue
		}
		if response.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("GET %s is missing security headers", path)
		}
		if !strings.Contains(response.Header().Get("Content-Type"), "text/html") {
			continue
		}

		document, err := html.Parse(strings.NewReader(response.Body.String()))
		if err != nil {
			t.Errorf("parse GET %s response: %v", path, err)
			continue
		}
		for _, destination := range documentURLs(document) {
			parsed, err := url.Parse(destination)
			if err != nil {
				t.Errorf("GET %s contains invalid URL %q: %v", path, destination, err)
				continue
			}
			if strings.EqualFold(parsed.Host, "armypubs.army.mil") && strings.HasSuffix(strings.ToLower(parsed.Path), ".aspx") {
				t.Errorf("GET %s links to legacy ArmyPubs URL %q", path, destination)
			}
			if parsed.IsAbs() || parsed.Host != "" || (parsed.Scheme != "" && parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Path == "" {
				continue
			}
			parsed.Fragment = ""
			queue = append(queue, parsed.RequestURI())
		}
	}

	if len(visited) < 20 {
		t.Errorf("crawl visited %d URLs, want at least 20", len(visited))
	}
}

func documentURLs(document *html.Node) []string {
	var destinations []string
	var visit func(*html.Node)
	visit = func(node *html.Node) {
		if node.Type == html.ElementNode {
			for _, attribute := range node.Attr {
				if (node.Data == "a" && attribute.Key == "href") || (node.Data == "link" && attribute.Key == "href") || (node.Data == "script" && attribute.Key == "src") || (node.Data == "img" && attribute.Key == "src") {
					destinations = append(destinations, attribute.Val)
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(document)
	return destinations
}
