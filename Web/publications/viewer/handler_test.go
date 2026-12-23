package viewer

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

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/publications"
)

type pdfResolverStub struct {
	product   download.Product
	err       error
	itemID    string
	format    string
	productID string
}

func (stub *pdfResolverStub) ResolvePublicationDownload(_ context.Context, itemID, format, productID string) (download.Product, error) {
	stub.itemID, stub.format, stub.productID = itemID, format, productID
	return stub.product, stub.err
}

func (stub *pdfResolverStub) ResolveFormDownload(context.Context, string, string, string) (download.Product, error) {
	return download.Product{}, download.ErrNotFound
}

type pdfSourceStub struct {
	file download.File
	err  error
}

func (stub pdfSourceStub) Open(context.Context, download.Product) (download.File, error) {
	return stub.file, stub.err
}

type serviceStub struct {
	document models.PublicationDocument
	err      error
}

func (stub serviceStub) GetContent(
	_ context.Context,
	_ models.PublicationID,
) (models.PublicationDocument, error) {
	return stub.document, stub.err
}

func TestPublicationViewerRendersCompleteDocument(t *testing.T) {
	handler := testHandler(t, testService())
	response := request(t, handler, "/publications/fm-3-0/viewer")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	for _, want := range []string{
		"<!doctype html>",
		"FM 3-0 — Operations",
		`src="/static/js/viewer-sidebar.js"`,
		`src="/static/js/print-record.js"`,
		`data-print-record`,
		`data-publication-sidebar`,
		`href="#introduction"`,
		"Introduction",
		"Multidomain operations",
		`id="introduction"`,
		`id="multidomain-operations"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("response does not contain %q", want)
		}
	}

	if strings.Contains(body, `href="#multidomain-operations"`) {
		t.Error("sidebar contains a paragraph link")
	}
	if strings.Contains(body, "Source page") {
		t.Error("publication displays source-page metadata")
	}
}

func TestNodeRouteRendersContextAndCurrentNode(t *testing.T) {
	handler := testHandler(t, testService())
	response := request(t, handler, "/publications/fm-3-0/viewer/multidomain-operations")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	body := response.Body.String()
	if !strings.Contains(body, "Introduction") || !strings.Contains(body, "Multidomain operations") {
		t.Error("node route does not render publication context")
	}

	if !strings.Contains(body, `id="multidomain-operations" class="publication-node-current `) {
		t.Error("requested node is not marked current")
	}
}

func TestLegacyNodeRouteStillRendersViewer(t *testing.T) {
	handler := testHandler(t, testService())
	response := request(t, handler, "/publications/fm-3-0/multidomain-operations")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `id="multidomain-operations" class="publication-node-current `) {
		t.Errorf("legacy node response = %d, want current viewer node", response.Code)
	}
}

func TestViewerMapsMissingResourcesToNotFound(t *testing.T) {
	handler := testHandler(t, serviceStub{err: publications.ErrNotFound})

	handler = testHandler(t, testService())
	if response := request(t, handler, "/publications/fm-3-0/viewer/missing"); response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "Page not found") {
		t.Errorf("part response = %d %q, want custom not found page", response.Code, response.Body.String())
	}
}

func TestViewerDoesNotExposeUnexpectedErrors(t *testing.T) {
	handler := testHandler(t, serviceStub{err: errors.New("repository unavailable")})
	response := request(t, handler, "/publications/fm-3-0/viewer")

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}

	if strings.Contains(response.Body.String(), "repository unavailable") {
		t.Error("response exposes the internal error")
	}
}

func TestViewerReportsUnavailableContentForMetadataOnlyPublication(t *testing.T) {
	handler := testHandler(t, serviceStub{document: models.PublicationDocument{Publication: models.Publication{
		ID:                "ar-25-50",
		PublicationNumber: "AR 25-50",
		Title:             "Preparing and Managing Correspondence",
	}}})

	response := request(t, handler, "/publications/ar-25-50/viewer")
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	if !strings.Contains(response.Body.String(), "Publication content unavailable") {
		t.Error("viewer response does not explain unavailable extracted content")
	}
}

func TestViewerRejectsInvalidContentHierarchy(t *testing.T) {
	service := testService()
	service.document.ContentNodes[0].Sequence = 0

	response := request(t, testHandler(t, service), "/publications/fm-3-0/viewer")
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}

func TestViewerEscapesPublicationContent(t *testing.T) {
	service := testService()
	service.document.Publication.Title = `<script>alert("title")</script>`
	service.document.ContentNodes[0].SourceText = `<img src=x onerror=alert("content")>`

	response := request(t, testHandler(t, service), "/publications/fm-3-0/viewer")
	body := response.Body.String()

	if strings.Contains(body, `<script>alert("title")</script>`) {
		t.Error("title was rendered as unescaped HTML")
	}

	if strings.Contains(body, `<img src=x`) {
		t.Error("part content was rendered as unescaped HTML")
	}
}

func TestPDFViewerRendersMetadataOnlyPublication(t *testing.T) {
	publication := models.Publication{
		ID: "ar-25-50", PublicationNumber: "AR 25-50", Title: "Correspondence", LifecycleStatus: models.LifecycleCurrent,
		Products: []models.Product{{ID: "pdf", Label: "Download PDF", Format: "PDF", BlobKey: "army-publications/PUB/AR/AR-25-50.pdf", Available: true}},
	}
	handler, _ := testPDFHandler(t, publication, serviceStub{err: publications.ErrNotFound})
	response := request(t, handler, "/publications/ar-25-50/viewer/pdf")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	for _, want := range []string{
		"AR 25-50",
		`type="module"`,
		`/static/js/pdf-viewer.js`,
		`data-source="/publications/ar-25-50/viewer/pdf/source?product=pdf"`,
		`data-initial-page="1"`,
		`data-initial-find=""`,
		"Contents",
		"Download PDF",
		`data-pdf-find-open`,
		`data-pdf-find `,
		`data-pdf-find-input`,
		`data-pdf-find-previous`,
		`data-pdf-find-next`,
		`data-pdf-find-case`,
		`data-pdf-find-whole-word`,
		`data-pdf-find-status`,
		`data-pdf-find-close`,
		`class="pdfViewer"`,
		`data-pdf-reader-mode`,
		"Reader view",
		`data-pdf-fullscreen`,
		"Full screen",
		"Press Esc to exit",
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("response does not contain %q", want)
		}
	}
}

func TestPDFViewerDoesNotFallbackFromRequestedProduct(t *testing.T) {
	publication := models.Publication{
		ID: "ar-25-50", PublicationNumber: "AR 25-50", Title: "Correspondence", LifecycleStatus: models.LifecycleCurrent,
		Products: []models.Product{{ID: "current", Label: "Download PDF", Format: "PDF", BlobKey: "army-publications/PUB/AR/AR-25-50.pdf", Available: true}},
	}
	handler, _ := testPDFHandler(t, publication, serviceStub{err: publications.ErrNotFound})

	response := request(t, handler, "/publications/ar-25-50/viewer/pdf?product=missing")
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", response.Code)
	}
	if !strings.Contains(response.Body.String(), "requested PDF product is not available") {
		t.Error("response did not explain the unavailable requested product")
	}
}

func TestPDFViewerReadsInitialFindQuery(t *testing.T) {
	publication := models.Publication{
		ID: "ar-25-50", PublicationNumber: "AR 25-50", Title: "Correspondence", LifecycleStatus: models.LifecycleCurrent,
		Products: []models.Product{{ID: "pdf", Label: "Download PDF", Format: "PDF", BlobKey: "army-publications/PUB/AR/AR-25-50.pdf", Available: true}},
	}
	handler, _ := testPDFHandler(t, publication, serviceStub{err: publications.ErrNotFound})

	longASCII := strings.Repeat("a", 250)
	longUTF8 := strings.Repeat("é", 210)
	tests := []struct {
		name      string
		path      string
		wantAttr  string
		forbidRaw string
	}{
		{
			name:     "whitespace collapsed",
			path:     "/publications/ar-25-50/viewer/pdf?find=%20correspondence%09%20policy%20",
			wantAttr: `data-initial-find="correspondence policy"`,
		},
		{
			name:     "whitespace only becomes empty",
			path:     "/publications/ar-25-50/viewer/pdf?find=%20%09%0A",
			wantAttr: `data-initial-find=""`,
		},
		{
			name:     "long query capped at 200 characters",
			path:     "/publications/ar-25-50/viewer/pdf?find=" + longASCII,
			wantAttr: `data-initial-find="` + strings.Repeat("a", 200) + `"`,
		},
		{
			name:     "multibyte UTF-8 query capped safely by rune",
			path:     "/publications/ar-25-50/viewer/pdf?find=" + longUTF8,
			wantAttr: `data-initial-find="` + strings.Repeat("é", 200) + `"`,
		},
		{
			name:      "HTML characters are escaped",
			path:      `/publications/ar-25-50/viewer/pdf?find=%3Cscript%3Ealert(%22x%22)%3C%2Fscript%3E`,
			wantAttr:  `data-initial-find="&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;"`,
			forbidRaw: `<script>alert("x")</script>`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := request(t, handler, test.path)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", response.Code)
			}
			body := response.Body.String()
			if !strings.Contains(body, test.wantAttr) {
				t.Errorf("response missing %s", test.wantAttr)
			}
			if test.forbidRaw != "" && strings.Contains(body, test.forbidRaw) {
				t.Errorf("response contains unescaped %q", test.forbidRaw)
			}
		})
	}
}

func TestPDFViewerReadsInitialPageQuery(t *testing.T) {
	publication := models.Publication{
		ID: "ar-25-50", PublicationNumber: "AR 25-50", Title: "Correspondence", LifecycleStatus: models.LifecycleCurrent,
		Products: []models.Product{{ID: "pdf", Label: "Download PDF", Format: "PDF", BlobKey: "army-publications/PUB/AR/AR-25-50.pdf", Available: true}},
	}
	handler, _ := testPDFHandler(t, publication, serviceStub{err: publications.ErrNotFound})
	tests := []struct {
		name     string
		path     string
		wantPage string
	}{
		{name: "positive page", path: "/publications/ar-25-50/viewer/pdf?page=19", wantPage: "19"},
		{name: "zero falls back to 1", path: "/publications/ar-25-50/viewer/pdf?page=0", wantPage: "1"},
		{name: "negative falls back to 1", path: "/publications/ar-25-50/viewer/pdf?page=-3", wantPage: "1"},
		{name: "non-numeric falls back to 1", path: "/publications/ar-25-50/viewer/pdf?page=abc", wantPage: "1"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := request(t, handler, test.path)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", response.Code)
			}
			body := response.Body.String()
			if !strings.Contains(body, `data-initial-page="`+test.wantPage+`"`) {
				t.Errorf("response missing data-initial-page=%q", test.wantPage)
			}
			if !strings.Contains(body, `value="`+test.wantPage+`"`) {
				t.Errorf("response missing initial input value=%q", test.wantPage)
			}
		})
	}
}

func TestPDFViewerSelectsRequestedEligibleProduct(t *testing.T) {
	publication := models.Publication{
		ID: "ar-25-50", PublicationNumber: "AR 25-50", Title: "Correspondence", LifecycleStatus: models.LifecycleCurrent,
		Products: []models.Product{
			{ID: "default", Label: "Default PDF", Format: "PDF", BlobKey: "default.pdf", Available: true},
			{ID: "resolved", Label: "Resolved PDF", Format: "PDF", BlobKey: "resolved.pdf", Available: true},
		},
	}
	handler, _ := testPDFHandler(t, publication, serviceStub{err: publications.ErrNotFound})
	response := request(t, handler, "/publications/ar-25-50/viewer/pdf?product=resolved&page=7")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	for _, want := range []string{
		`data-source="/publications/ar-25-50/viewer/pdf/source?product=resolved"`,
		`data-initial-page="7"`,
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("response missing %q", want)
		}
	}
}

func TestPDFViewerRejectsRequestedIneligibleProduct(t *testing.T) {
	publication := models.Publication{
		ID: "ar-25-50", Products: []models.Product{{ID: "external", Format: "PDF", BlobKey: "external.pdf", Available: true, External: true}},
	}
	handler, _ := testPDFHandler(t, publication, serviceStub{err: publications.ErrNotFound})
	if response := request(t, handler, "/publications/ar-25-50/viewer/pdf?product=external"); response.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", response.Code)
	}
}

func TestPDFViewerRejectsExternalAndUnavailableProducts(t *testing.T) {
	for _, product := range []models.Product{
		{ID: "pdf", Format: "PDF", BlobKey: "publication.pdf", Available: true, External: true},
		{ID: "pdf", Format: "PDF", BlobKey: "publication.pdf", Available: false},
		{ID: "pdf", Format: "PDF", Available: true},
	} {
		publication := models.Publication{ID: "example", Products: []models.Product{product}}
		handler, _ := testPDFHandler(t, publication, serviceStub{err: publications.ErrNotFound})
		if response := request(t, handler, "/publications/example/viewer/pdf"); response.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", response.Code)
		}
	}
}

func TestPDFSourceForcesPDFContentType(t *testing.T) {
	resolver := &pdfResolverStub{product: download.Product{ID: "42", Format: "pdf", BlobKey: "army-publications/PUB/FM/FM-3-0/FM-3-0.pdf"}}
	service := download.NewService(pdfSourceStub{file: download.File{Body: io.NopCloser(bytes.NewBufferString("pdf")), Name: "FM-3-0.pdf", ContentType: "text/plain", ContentLength: 3}})
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), catalog.NewService(viewerCatalogStub{publication: testService().document.Publication}), publications.NewContentService(testService()), PDFDependencies{Resolver: resolver, Service: service})
	response := request(t, mux, "/publications/fm-3-0/viewer/pdf/source?product=42")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if got := response.Header().Get("Content-Type"); got != "application/pdf" {
		t.Errorf("Content-Type = %q, want application/pdf", got)
	}
}

func TestPDFSourceStreamsInline(t *testing.T) {
	handler, resolver := testPDFHandler(t, testService().document.Publication, testService())
	response := request(t, handler, "/publications/fm-3-0/viewer/pdf/source?product=42")
	if response.Code != http.StatusOK || response.Body.String() != "pdf" {
		t.Fatalf("response = %d %q", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Disposition"); got != `inline; filename=FM-3-0.pdf` {
		t.Errorf("Content-Disposition = %q", got)
	}
	if resolver.itemID != "fm-3-0" || resolver.format != "pdf" || resolver.productID != "42" {
		t.Errorf("resolver request = (%q, %q, %q)", resolver.itemID, resolver.format, resolver.productID)
	}
}

func testPDFHandler(t *testing.T, publication models.Publication, repository publications.ContentRepository) (http.Handler, *pdfResolverStub) {
	t.Helper()
	resolver := &pdfResolverStub{product: download.Product{ID: "42", Format: "pdf", BlobKey: "army-publications/PUB/FM/FM-3-0/FM-3-0.pdf"}}
	service := download.NewService(pdfSourceStub{file: download.File{Body: io.NopCloser(bytes.NewBufferString("pdf")), Name: "FM-3-0.pdf", ContentType: "application/pdf", ContentLength: 3}})
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), catalog.NewService(viewerCatalogStub{publication: publication}), publications.NewContentService(repository), PDFDependencies{Resolver: resolver, Service: service})
	return mux, resolver
}

func testHandler(t *testing.T, repository publications.ContentRepository) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	content := publications.NewContentService(repository)
	RegisterRoutes(mux, logger, catalog.NewService(viewerCatalogStub{publication: testService().document.Publication}), content)
	return mux
}

type viewerCatalogStub struct {
	publication models.Publication
}

func (stub viewerCatalogStub) List(context.Context, catalog.Query, int) (catalog.Page, error) {
	return catalog.Page{}, nil
}

func (stub viewerCatalogStub) GetItem(ctx context.Context, kind models.CatalogItemKind, id string) (models.CatalogItem, error) {
	if kind != models.CatalogItemKindPublication {
		return models.CatalogItem{}, catalog.ErrNotFound
	}
	return models.CatalogItem{
		ID:           id,
		Kind:         kind,
		Number:       stub.publication.PublicationNumber,
		Title:        stub.publication.Title,
		Status:       models.CatalogStatusActive,
		Products:     append([]models.Product(nil), stub.publication.Products...),
		Distribution: stub.publication.Distribution,
	}, nil
}

func request(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	return response
}

func testService() serviceStub {
	return serviceStub{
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
}
