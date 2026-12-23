package browse

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

type repositoryStub struct {
	page  catalog.Page
	query catalog.Query
	item  models.CatalogItem
	err   error
}

// List records the normalized query and returns the configured page or error.
func (stub *repositoryStub) List(_ context.Context, query catalog.Query, _ int) (catalog.Page, error) {
	stub.query = query
	return stub.page, stub.err
}

func (stub *repositoryStub) GetItem(_ context.Context, id string) (models.CatalogItem, error) {
	if stub.item.ID == id {
		return stub.item, nil
	}
	return models.CatalogItem{}, catalog.ErrNotFound
}

func TestBrowseReturnsMixedCatalogPage(t *testing.T) {
	stub := &repositoryStub{page: catalog.Page{Items: []models.CatalogItem{
		{ID: "ar-1", Kind: models.CatalogItemKindPublication, Number: "AR 1-1", Type: "ar", Title: "Planning", Status: models.CatalogStatusActive, Access: models.CatalogAccessPublic, Products: []models.Product{{ID: "pdf", Label: "PDF", Format: "pdf", BlobKey: "publications/ar-1.pdf", Available: true}}},
		{ID: "da-form-1", Kind: models.CatalogItemKindForm, Number: "DA FORM 1", Type: "da_form", Title: "Form", Status: models.CatalogStatusActive, Access: models.CatalogAccessPublic},
	}, TotalItems: 2, TotalPages: 1, Facets: catalog.CanonicalFacets()}}
	handler := testHandler(stub)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/browse?kind=form&type=da_form", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	body := response.Body.String()
	if len(body) > 250_000 {
		t.Errorf("Browse response size = %d bytes, want bounded server-rendered page", len(body))
	}
	for _, want := range []string{"Browse publications and forms", "browse-workspace", "browse-sidebar", "browse-pill-group", "browse-table", "Publications and forms", "AR 1-1", "DA FORM 1", "/publications/ar-1", "/publications/ar-1/viewer/pdf", "/forms/da-form-1", "/browse/publication/ar-1/detail", "data-browse-detail-link", `id="browse-detail-dialog"`, `/static/js/browse-detail-dialog.js`, "2 catalog items"} {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q", want)
		}
	}
	for _, want := range []string{`<details class="browse-filter-pane" data-browse-filter-pane>`, `class="browse-filter-toggle"`, `active</span>`, `/static/js/browse-filter-pane.js`} {
		if !strings.Contains(body, want) {
			t.Errorf("Browse filter pane does not contain %q", want)
		}
	}
	if strings.Contains(body, `<details class="browse-filter-pane" data-browse-filter-pane open`) {
		t.Error("Browse filter pane is open in server HTML; mobile should default minimized")
	}
	for _, want := range []string{`data-browse-query-form`, `/static/js/browse-query-form.js`, `name="status"`, `value="active"`, `name="availability"`, `value="available"`, `data-implicit-default`} {
		if !strings.Contains(body, want) {
			t.Errorf("Browse form does not contain query normalization hook %q", want)
		}
	}
	if strings.Contains(body, `class="font-bold text-white"`) || !strings.Contains(body, `class="font-bold text-theme-text"`) {
		t.Error("result title does not use theme-aware text color")
	}
	if len(stub.query.Kinds) != 1 || stub.query.Kinds[0] != models.CatalogItemKindForm || len(stub.query.Types) != 1 || stub.query.Types[0] != "da_form" {
		t.Errorf("parsed query = %+v, want form/da_form", stub.query)
	}
}

func TestBrowseDetailReturnsCatalogFragment(t *testing.T) {
	item := models.CatalogItem{
		ID: "ar-1", Kind: models.CatalogItemKindPublication, Number: "AR 1-1", Type: "ar", Title: "Planning",
		Status: models.CatalogStatusActive, ProponentLabel: "G-3/5/7", Access: models.CatalogAccessPublic,
		Availability: models.CatalogAvailabilityAvailable, Products: []models.Product{{ID: "pdf", Label: "PDF", Format: "pdf", BlobKey: "publications/ar-1.pdf", Available: true}},
	}
	response := httptest.NewRecorder()
	testHandler(&repositoryStub{item: item}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/browse/publication/ar-1/detail", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	body := response.Body.String()
	for _, want := range []string{`data-browse-detail-fragment`, `id="browse-detail-heading"`, "AR 1-1", "Planning", "G-3/5/7", `href="/publications/ar-1/viewer/pdf"`, "View publication", `href="/publications/ar-1"`} {
		if !strings.Contains(body, want) {
			t.Errorf("detail fragment does not contain %q", want)
		}
	}
	if strings.Contains(body, "<!doctype html>") {
		t.Error("detail endpoint returned a full page instead of a fragment")
	}
}

func TestBrowseDetailHidesRestrictedDestination(t *testing.T) {
	item := models.CatalogItem{
		ID: "restricted", Kind: models.CatalogItemKindPublication, Number: "AR X", Type: "ar", Title: "Restricted",
		Status: models.CatalogStatusActive, Access: models.CatalogAccessRestricted, Availability: models.CatalogAvailabilityAvailable,
		Products: []models.Product{{Label: "PDF", URL: "https://restricted.example/document", Available: true, CACRestricted: true}},
	}
	response := httptest.NewRecorder()
	testHandler(&repositoryStub{item: item}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/browse/publication/restricted/detail", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if strings.Contains(response.Body.String(), "https://restricted.example") || !strings.Contains(response.Body.String(), "restricted distribution") {
		t.Error("restricted detail exposed a product destination or omitted restriction guidance")
	}
}

func TestBrowseDetailRejectsInvalidOrMissingItem(t *testing.T) {
	for _, path := range []string{"/browse/bad/id/detail", "/browse/form/missing/detail"} {
		response := httptest.NewRecorder()
		testHandler(&repositoryStub{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", path, response.Code)
		}
	}
}

func TestBrowseRejectsInvalidRecognizedQuery(t *testing.T) {
	response := httptest.NewRecorder()
	testHandler(&repositoryStub{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/browse?sort=relevance", nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.Code)
	}
	body := response.Body.String()
	for _, want := range []string{
		"Check the selected Browse filters",
		"Sort has an invalid value",
		"browse-pill-group",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("400 response does not contain %q", want)
		}
	}
}

func TestBrowseReturnsHTMXResultsFragment(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/browse", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	testHandler(&repositoryStub{}).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	body := response.Body.String()
	if !strings.Contains(body, `id="browse-results"`) || strings.Contains(body, "<!doctype html>") {
		t.Errorf("HTMX response is not a results fragment: %q", body)
	}
}

func TestBrowseReturnsHTMXWorkspaceFragment(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/browse?type=ar", nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Target", "browse-workspace")
	response := httptest.NewRecorder()
	testHandler(&repositoryStub{page: catalog.Page{Facets: catalog.CanonicalFacets()}}).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	body := response.Body.String()
	for _, want := range []string{`id="browse-workspace"`, `id="browse-results"`, `name="type" value="ar"`, `Type: AR`} {
		if !strings.Contains(body, want) {
			t.Errorf("HTMX workspace fragment does not contain %q", want)
		}
	}
	if strings.Contains(body, "<!doctype html>") {
		t.Error("HTMX workspace response unexpectedly contained a full document")
	}
}

func TestBrowseAccessibilityAndFormPreservationContracts(t *testing.T) {
	stub := &repositoryStub{page: catalog.Page{
		Items: []models.CatalogItem{
			{
				ID: "ar-1", Kind: models.CatalogItemKindPublication, Number: "AR 1-1", Type: "ar",
				Title: "Planning", Status: models.CatalogStatusRescinded, Access: models.CatalogAccessPublic,
				Products: []models.Product{{ID: "pdf", Label: "PDF", Format: "pdf", URL: "https://example.mil/ar-1.pdf", Available: true, External: true}},
			},
		},
		TotalItems: 1,
		TotalPages: 1,
		Facets:     catalog.CanonicalFacets(),
	}}
	response := httptest.NewRecorder()
	testHandler(stub).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/browse?type=ar&status=rescinded", nil))
	body := response.Body.String()
	for _, want := range []string{
		`<th scope="col">Status</th>`,
		`browse-status-rescinded`,
		`Rescinded`,
		`browse-card-list`,
		`Open PDF`,
		`for AR 1-1`,
		`role="status" aria-live="polite"`,
		`aria-label="Catalog record details"`,
		`data-browse-sort-form`,
		`<input type="hidden" name="type" value="ar">`,
		`<option value="all">All statuses</option>`,
		`<option value="all">All availability</option>`,
		`data-tooltip="Training Circulars"`,
		`hx-swap="outerHTML show:window:top"`,
		`/static/vendor/htmx.min.js`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Browse page does not contain %q", want)
		}
	}
	if strings.Contains(body, `id="browse-results" class="browse-results" aria-labelledby="browse-results-heading" aria-live="polite"`) {
		t.Error("aria-live should be scoped to the status count rather than the entire results section")
	}
}

func TestBrowseRendersProponentAndFormatMultiselects(t *testing.T) {
	facets := catalog.CanonicalFacets()
	count := int64(3)
	facets.Proponents = []catalog.FacetOption{{Value: "g-4", Label: "G-4", Count: &count}, {Value: "usace", Label: "USACE"}}
	response := httptest.NewRecorder()
	testHandler(&repositoryStub{page: catalog.Page{Facets: facets}}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/browse?proponent=g-4&proponent=usace&format=pdf&format=epub", nil))
	body := response.Body.String()
	for _, want := range []string{
		`class="browse-multiselect`,
		`type="checkbox" name="proponent" value="g-4" checked`,
		`type="checkbox" name="proponent" value="usace" checked`,
		`type="checkbox" name="format" value="pdf" checked`,
		`type="checkbox" name="format" value="epub" checked`,
		`G-4`,
		`(3)`,
		`Counts reflect applied filters.`,
		`2 selected`,
		`title="Training Circulars"`,
		`aria-label="TC: Training Circulars"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Browse body does not contain %q", want)
		}
	}
	if strings.Contains(body, `>All</a>`) {
		t.Error("Browse still renders redundant All pill")
	}
}

func TestBrowsePreservesMissingSelectedProponentWithoutCounts(t *testing.T) {
	response := httptest.NewRecorder()
	testHandler(&repositoryStub{page: catalog.Page{Facets: catalog.CanonicalFacets()}}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/browse?proponent=not-recorded", nil))
	body := response.Body.String()
	for _, want := range []string{
		`type="checkbox" name="proponent" value="not-recorded" checked`,
		`data-multiselect-search-label>not-recorded</span>`,
		`>Proponent: not-recorded</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Browse body does not preserve missing selected proponent %q", want)
		}
	}
	if strings.Contains(body, "Counts reflect applied filters.") || strings.Contains(body, "not-recorded (0)") {
		t.Error("count-free response rendered a fabricated count")
	}
}

func TestBrowseCountedAndUncountedResponses(t *testing.T) {
	for _, tc := range []struct {
		name, target, extra string
		status              int
	}{
		{"page", "", "", http.StatusOK},
		{"workspace", "browse-workspace", "", http.StatusOK},
		{"sort results", "browse-results", "&sort=title", http.StatusOK},
		{"page results", "browse-results", "&page=2", http.StatusOK},
		{"invalid query", "", "&page=bad", http.StatusBadRequest},
		{"server error", "", "", http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			zero := int64(0)
			one := int64(1)
			facets := catalog.CanonicalFacets()
			facets.Kinds[1].Count = &zero
			facets.Proponents = []catalog.FacetOption{
				{Value: "absent", Label: "absent", Count: &zero},
				{Value: "no-matches", Label: "No matches", Count: &zero},
				{Value: "matches", Label: "Matches", Count: &one},
				{Value: "uncounted", Label: "Uncounted"},
			}
			stub := &repositoryStub{page: catalog.Page{Facets: facets}}
			if tc.status == http.StatusInternalServerError {
				stub.err = errors.New("facet aggregation failed")
			}
			request := httptest.NewRequest(http.MethodGet, "/browse?kind=form&proponent=absent"+tc.extra, nil)
			if tc.target != "" {
				request.Header.Set("HX-Request", "true")
				request.Header.Set("HX-Target", tc.target)
			}
			response := httptest.NewRecorder()
			testHandler(stub).ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d", response.Code, tc.status)
			}
			body := response.Body.String()
			if tc.target == "browse-results" {
				if strings.Contains(body, `id="browse-filter-form"`) || !strings.Contains(body, `id="browse-results"`) {
					t.Error("results-only response should not include the sidebar")
				}
				return
			}
			wantLabel := "Forms"
			if tc.status == http.StatusOK {
				wantLabel += " (0)"
				for _, value := range []string{"matches", "uncounted"} {
					if !strings.Contains(body, `name="proponent" value="`+value+`"`) {
						t.Errorf("response missing proponent option %q", value)
					}
				}
				if strings.Contains(body, `name="proponent" value="no-matches"`) {
					t.Error("response shows an unselected zero-count proponent")
				}
			}
			for _, want := range []string{
				`<option value="form" selected>` + wantLabel + `</option>`,
				`type="checkbox" name="proponent" value="absent" checked`,
				`>Proponent: absent</span>`,
				`href="/browse?kind=form"`,
				`<option value="all">All statuses</option>`,
				`href="/browse?kind=form&amp;proponent=absent&amp;type=ar"`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("response missing %q", want)
				}
			}
			if got := strings.Contains(body, "Counts reflect applied filters."); got != (tc.status == http.StatusOK) {
				t.Errorf("count hint present = %t, status %d", got, tc.status)
			}
		})
	}
}

func TestBrowseResultCarriesReturnURLToFullDetail(t *testing.T) {
	stub := &repositoryStub{page: catalog.Page{Items: []models.CatalogItem{{ID: "ar-1", Kind: models.CatalogItemKindPublication, Number: "AR 1-1", Type: "ar", Status: models.CatalogStatusActive}}, TotalItems: 1, TotalPages: 1, Facets: catalog.CanonicalFacets()}}
	response := httptest.NewRecorder()
	testHandler(stub).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/browse?kind=publication&type=ar", nil))
	if !strings.Contains(response.Body.String(), `/publications/ar-1?return=%2Fbrowse%3Fkind%3Dpublication%26type%3Dar`) {
		t.Errorf("Browse result does not preserve return URL: %s", response.Body.String())
	}
}

func testHandler(repository catalog.Repository) http.Handler {
	mux := http.NewServeMux()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	RegisterRoutes(mux, logger, catalog.NewService(repository))
	return mux
}
