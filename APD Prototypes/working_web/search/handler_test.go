package search

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	domainsearch "code.cdso.army.mil/ai2c/armypubs/app/internal/search"
)

type searcherStub struct {
	page            domainsearch.Page
	publicationPage domainsearch.PublicationPage
	err             error
}

func newTestSearchMux(svc *domainsearch.Service, deps Dependencies) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), svc, deps)
	return mux
}

func (s searcherStub) Search(context.Context, domainsearch.Query, int) (domainsearch.Page, error) {
	return s.page, s.err
}

func (s searcherStub) SearchPublications(context.Context, domainsearch.Query, int) (domainsearch.PublicationPage, error) {
	return s.publicationPage, s.err
}

func TestSearchRendersUnconfiguredMessageWhenServiceNil(t *testing.T) {
	mux := newTestSearchMux(nil, Dependencies{})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=contracting", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Full-text search is not configured") {
		t.Errorf("body missing unconfigured notice")
	}
}

func TestSearchRendersResultsAndEscapesContent(t *testing.T) {
	svc := domainsearch.NewService(searcherStub{
		publicationPage: domainsearch.PublicationPage{
			Items: []domainsearch.PublicationResult{{
				PublicationID:     "pub-1",
				PublicationNumber: "AR 70-13",
				Title:             "MANAGEMENT AND OVERSIGHT OF SERVICE ACQUISITIONS",
				Citations: []domainsearch.Result{{
					PublicationNumber: "AR 70-13",
					Title:             "MANAGEMENT AND OVERSIGHT OF SERVICE ACQUISITIONS",
					HeadingPath:       "Chapter 2 Roles and Responsibilities",
					Label:             "2-3. Contracting offices",
					MatchedNodeID:     "para-2-3",
					Pages:             []string{"3"},
					Snippet:           `All requiring activities <script>alert(1)</script> have a designated contracting office.`,
				}},
			}},
		},
	})
	mux := newTestSearchMux(svc, Dependencies{})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=contracting+offices", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"AR 70-13", "Chapter 2 Roles and Responsibilities", "para-2-3", "p. 3", "&lt;script&gt;"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Error("snippet was not HTML-escaped")
	}
}

func TestSearchHandlesUpstreamFailure(t *testing.T) {
	svc := domainsearch.NewService(searcherStub{err: errors.New("elasticsearch timeout")})
	mux := newTestSearchMux(svc, Dependencies{})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=test", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "elasticsearch timeout") {
		t.Error("internal error leaked into HTML response")
	}
}

func TestSearchRendersGroupedPublicationsWithCitationSpans(t *testing.T) {
	svc := domainsearch.NewService(searcherStub{
		publicationPage: domainsearch.PublicationPage{
			Items: []domainsearch.PublicationResult{
				{
					PublicationID:     "pub-ar-70-13",
					PublicationNumber: "AR 70-13",
					Title:             "MANAGEMENT AND OVERSIGHT OF SERVICE ACQUISITIONS",
					Citations: []domainsearch.Result{{
						HeadingPath:   "Chapter 2",
						Label:         "2-5. Contracting officer's representative",
						MatchedNodeID: "para-2-5",
						Pages:         []string{"3"},
						Spans:         []domainsearch.Span{{PageIndex: 6, PageLabel: "3", Bounds: [][4]float64{{72, 610, 270, 620}}}},
						Snippet:       "First citation in AR 70-13.",
					}, {
						PublicationNumber: "AR 70-13",
						Title:             "MANAGEMENT AND OVERSIGHT OF SERVICE ACQUISITIONS",
						HeadingPath:       "Chapter 3",
						Label:             "3-1. Planning",
						MatchedNodeID:     "para-3-1",
						Pages:             []string{"5"},
						Snippet:           "Second citation in AR 70-13.",
					}},
				},
				{
					PublicationID:     "pub-fm-3-0",
					PublicationNumber: "FM 3-0",
					Title:             "OPERATIONS",
					Citations: []domainsearch.Result{{
						Label:         "1-1. Overview",
						MatchedNodeID: "para-1-1",
						Pages:         []string{"1"},
						Snippet:       "Citation in FM 3-0.",
					}},
				},
				{
					PublicationID:     "pub-adp-1",
					PublicationNumber: "ADP 1",
					Title:             "THE ARMY",
					Citations: []domainsearch.Result{{
						Label:         "1-2. Mission",
						MatchedNodeID: "para-1-2",
						Pages:         []string{"2"},
						Snippet:       "Citation in ADP 1.",
					}},
				},
				{
					PublicationID:     "pub-ar-600-20",
					PublicationNumber: "AR 600-20",
					Title:             "ARMY COMMAND POLICY",
					Citations: []domainsearch.Result{{
						Label:         "2-1. Command",
						MatchedNodeID: "para-2-1",
						Pages:         []string{"4"},
						Snippet:       "Citation in AR 600-20.",
					}},
				},
			},
		},
	})
	mux := newTestSearchMux(svc, Dependencies{})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=contracting", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	idx1 := strings.Index(body, "AR 70-13")
	idx2 := strings.Index(body, "FM 3-0")
	idx3 := strings.Index(body, "ADP 1")
	idx4 := strings.Index(body, "AR 600-20")
	if idx1 < 0 || idx2 < 0 || idx3 < 0 || idx4 < 0 {
		t.Fatalf("expected grouped publications in output, got indices (%d, %d, %d, %d)", idx1, idx2, idx3, idx4)
	}
	if !(idx1 < idx2 && idx2 < idx3 && idx3 < idx4) {
		t.Errorf("publications out of relevance order: AR 70-13=%d FM 3-0=%d ADP 1=%d AR 600-20=%d", idx1, idx2, idx3, idx4)
	}
	for _, want := range []string{
		"First citation in AR 70-13.",
		"Second citation in AR 70-13.",
		"Citation in FM 3-0.",
		"Citation in ADP 1.",
		"Citation in AR 600-20.",
		"Chapter 2",
		"p. 3",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	if !strings.Contains(body, "data-search-pdf-popup") {
		t.Error("expected right-hand PDF pop-up container in page")
	}
}

func TestSearchUsesStableIDAndSelectedPDFProduct(t *testing.T) {
	resolver := &searchResolverStub{products: map[string]download.Product{
		"85329": {ID: "newest", Format: "pdf", BlobKey: "newest.pdf"},
		"94237": {ID: "other", Format: "pdf", BlobKey: "other.pdf"},
	}}
	catalogService := catalog.NewService(searchCatalogStub{items: map[string]models.CatalogItem{
		"85329": {ID: "85329", Kind: models.CatalogItemKindPublication, Number: "AR 1", Products: []models.Product{{ID: "old", Format: "PDF", Available: true, BlobKey: "old.pdf"}, {ID: "newest", Format: "PDF", Available: true, BlobKey: "newest.pdf"}}},
		"94237": {ID: "94237", Kind: models.CatalogItemKindPublication, Number: "AR 1", Products: []models.Product{{ID: "other", Format: "PDF", Available: true, BlobKey: "other.pdf"}}},
	}})
	svc := domainsearch.NewService(searcherStub{publicationPage: domainsearch.PublicationPage{Items: []domainsearch.PublicationResult{
		{PublicationID: "pub-85329", PublicationNumber: "AR 1", Title: "Intended", Citations: []domainsearch.Result{{Spans: []domainsearch.Span{{PageIndex: 6}}}}},
		{PublicationID: "pub-94237", PublicationNumber: "AR 1", Title: "Different record", Citations: []domainsearch.Result{{Spans: []domainsearch.Span{{PageIndex: 2}}}}},
	}}})
	mux := newTestSearchMux(svc, Dependencies{Catalog: catalogService, Resolver: resolver, PDFEnabled: true})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=identity", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`/publications/85329`,
		`/publications/85329/viewer/pdf/source?product=newest`,
		`/publications/85329/viewer/pdf?product=newest&amp;page=7`,
		`/publications/94237/viewer/pdf/source?product=other`,
		`Preview PDF →`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	if strings.Contains(body, "product=old") {
		t.Error("selected PDF product was replaced by another catalog product")
	}
	if !strings.Contains(body, `data-page-number="7"`) {
		t.Error("citation did not retain its one-based PDF page number")
	}
}

func TestSearchKeepsCitationsWhenNoPDFResolves(t *testing.T) {
	catalogService := catalog.NewService(searchCatalogStub{items: map[string]models.CatalogItem{
		"85329": {ID: "85329", Kind: models.CatalogItemKindPublication, Number: "AR 1"},
	}})
	svc := domainsearch.NewService(searcherStub{publicationPage: domainsearch.PublicationPage{Items: []domainsearch.PublicationResult{{
		PublicationID: "pub-85329", PublicationNumber: "AR 1", Title: "No PDF", Citations: []domainsearch.Result{{Label: "1-1", Snippet: "The search snippet remains visible."}},
	}}}})
	mux := newTestSearchMux(svc, Dependencies{Catalog: catalogService, Resolver: &searchResolverStub{}, PDFEnabled: true})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=identity", nil))
	body := rec.Body.String()
	if !strings.Contains(body, "The search snippet remains visible.") {
		t.Error("citation snippet disappeared when no PDF could be resolved")
	}
	if strings.Contains(body, "data-citation-trigger") || strings.Contains(body, "Open PDF") {
		t.Error("PDF controls rendered without a valid resolved PDF")
	}
}

func TestCatalogPublicationIDMapsEPUBSIDsAndPreservesOthers(t *testing.T) {
	if got := catalogPublicationID("pub-85329"); got != "85329" {
		t.Errorf("catalogPublicationID(%q) = %q, want %q", "pub-85329", got, "85329")
	}
	for _, id := range []models.PublicationID{"fm-3-0", "pub-synthetic", "pub-", "85329"} {
		if got := catalogPublicationID(id); got != id {
			t.Errorf("catalogPublicationID(%q) = %q, want unchanged", id, got)
		}
	}
}

func TestSearchRendersPaginationAndEmptyLaterPage(t *testing.T) {
	firstPage := domainsearch.PublicationPage{
		HasNext: true,
		Items: []domainsearch.PublicationResult{{
			PublicationID:     "pub-1",
			PublicationNumber: "AR 1",
			Title:             "FIRST",
		}},
	}
	secondPage := domainsearch.PublicationPage{}
	searcher := paginationSearcher{pages: map[int]domainsearch.PublicationPage{1: firstPage, 2: secondPage}}
	mux := newTestSearchMux(domainsearch.NewService(&searcher), Dependencies{})

	first := httptest.NewRecorder()
	mux.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/search?q=contracting+%26+procurement", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first-page status = %d, want 200", first.Code)
	}
	for _, want := range []string{"Page 1", `href="/search?page=2&amp;q=contracting+%26+procurement"`, "#1"} {
		if !strings.Contains(first.Body.String(), want) {
			t.Errorf("first page missing %q", want)
		}
	}

	second := httptest.NewRecorder()
	mux.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/search?q=contracting+%26+procurement&page=2", nil))
	if second.Code != http.StatusOK {
		t.Fatalf("second-page status = %d, want 200", second.Code)
	}
	for _, want := range []string{"No publications are available on this page", `href="/search?q=contracting+%26+procurement"`} {
		if !strings.Contains(second.Body.String(), want) {
			t.Errorf("empty later page missing %q", want)
		}
	}
	if searcher.limits[1] != 11 || searcher.limits[2] != 11 {
		t.Errorf("grouped limits = %#v, want 11 for both pages", searcher.limits)
	}
}

func TestSearchRejectsInvalidPageBeforeSearch(t *testing.T) {
	searcher := paginationSearcher{}
	mux := newTestSearchMux(domainsearch.NewService(&searcher), Dependencies{})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=contracting&page=0", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if len(searcher.limits) != 0 {
		t.Errorf("search was called for invalid page: %#v", searcher.limits)
	}
}

type paginationSearcher struct {
	pages  map[int]domainsearch.PublicationPage
	limits map[int]int
}

func (s *paginationSearcher) Search(context.Context, domainsearch.Query, int) (domainsearch.Page, error) {
	return domainsearch.Page{}, nil
}

func (s *paginationSearcher) SearchPublications(_ context.Context, query domainsearch.Query, limit int) (domainsearch.PublicationPage, error) {
	if s.limits == nil {
		s.limits = make(map[int]int)
	}
	s.limits[query.Page] = limit
	return s.pages[query.Page], nil
}

func TestSearchReportsPublicationAndCitationCounts(t *testing.T) {
	svc := domainsearch.NewService(searcherStub{publicationPage: domainsearch.PublicationPage{Items: []domainsearch.PublicationResult{
		{PublicationID: "pub-1", PublicationNumber: "AR 1", Citations: []domainsearch.Result{{Snippet: "First citation."}, {Snippet: "Second citation."}}},
		{PublicationID: "pub-2", PublicationNumber: "AR 2", Citations: []domainsearch.Result{{Snippet: "Third citation."}}},
	}}})
	mux := newTestSearchMux(svc, Dependencies{})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=citation", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "2 relevant publications (3 matching sections on this page)") {
		t.Error("summary did not report the rendered publication and citation counts")
	}
}

func TestSearchPage(t *testing.T) {
	tests := []struct {
		name    string
		values  url.Values
		want    int
		wantErr bool
	}{
		{name: "omitted", values: url.Values{}, want: 1},
		{name: "second page", values: url.Values{"page": {"2"}}, want: 2},
		{name: "zero", values: url.Values{"page": {"0"}}, wantErr: true},
		{name: "negative", values: url.Values{"page": {"-1"}}, wantErr: true},
		{name: "non numeric", values: url.Values{"page": {"one"}}, wantErr: true},
		{name: "repeated", values: url.Values{"page": {"2", "3"}}, wantErr: true},
		{name: "over limit", values: url.Values{"page": {"1001"}}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := searchPage(test.values)
			if test.wantErr {
				if err == nil {
					t.Fatal("searchPage() error = nil, want error")
				}
				return
			}
			if err != nil || got != test.want {
				t.Errorf("searchPage() = %d, %v; want %d, nil", got, err, test.want)
			}
		})
	}
}

func TestSearchURL(t *testing.T) {
	if got, want := searchURL("contracting & procurement", 1), "/search?q=contracting+%26+procurement"; got != want {
		t.Errorf("searchURL() = %q, want %q", got, want)
	}
	if got, want := searchURL("contracting & procurement", 2), "/search?page=2&q=contracting+%26+procurement"; got != want {
		t.Errorf("searchURL() = %q, want %q", got, want)
	}
}

type searchResolverStub struct {
	products map[string]download.Product
}

func (stub *searchResolverStub) ResolvePublicationDownload(_ context.Context, itemID, _, _ string) (download.Product, error) {
	product, ok := stub.products[itemID]
	if !ok {
		return download.Product{}, download.ErrNotFound
	}
	return product, nil
}

func (stub *searchResolverStub) ResolveFormDownload(context.Context, string, string, string) (download.Product, error) {
	return download.Product{}, download.ErrNotFound
}

type searchCatalogStub struct {
	items map[string]models.CatalogItem
}

func (stub searchCatalogStub) List(context.Context, catalog.Query, int) (catalog.Page, error) {
	return catalog.Page{}, nil
}

func (stub searchCatalogStub) GetItem(_ context.Context, kind models.CatalogItemKind, id string) (models.CatalogItem, error) {
	item, ok := stub.items[id]
	if !ok || kind != models.CatalogItemKindPublication {
		return models.CatalogItem{}, catalog.ErrNotFound
	}
	return item, nil
}
