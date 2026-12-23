package publications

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
)

type downloadResolverStub struct {
	product   download.Product
	err       error
	itemID    string
	format    string
	productID string
}

func (stub *downloadResolverStub) ResolvePublicationDownload(_ context.Context, itemID, format, productID string) (download.Product, error) {
	stub.itemID, stub.format, stub.productID = itemID, format, productID
	return stub.product, stub.err
}

func (stub *downloadResolverStub) ResolveFormDownload(context.Context, string, string, string) (download.Product, error) {
	return download.Product{}, download.ErrNotFound
}

type downloadSourceStub struct {
	file download.File
	err  error
}

func (stub downloadSourceStub) Open(context.Context, download.Product) (download.File, error) {
	return stub.file, stub.err
}

type publicationRepositoryStub struct {
	document models.PublicationDocument
	err      error
}

func (stub publicationRepositoryStub) List(context.Context, catalog.Query, int) (catalog.Page, error) {
	return catalog.Page{}, stub.err
}

func (stub publicationRepositoryStub) GetItem(context.Context, models.CatalogItemKind, string) (models.CatalogItem, error) {
	if stub.err != nil {
		return models.CatalogItem{}, stub.err
	}
	publication := stub.document.Publication
	return models.CatalogItem{ID: string(publication.ID), Kind: models.CatalogItemKindPublication, Number: publication.PublicationNumber, Title: publication.Title, Type: publication.PublicationType, Collection: publication.Collection, Status: models.CatalogStatusActive, ProponentLabel: publication.Proponent, PIN: publication.PIN, RawDistribution: publication.DistributionStatement, Products: publication.Products}, nil
}

func TestPublicationRendersDetail(t *testing.T) {
	repository := publicationRepositoryStub{document: detailDocument()}
	repository.document.Publication.Products[0].External = true
	repository.document.Publication.Products[0].CACRestricted = true
	repository.document.Relationships = []models.Relationship{{
		Kind:                models.RelationshipKindSupersedes,
		TargetPublicationID: "fm-2-0",
		TargetVersionID:     "opaque-version-id",
		DisplayText:         "FM 2-0",
	}}
	response := detailRequest(t, repository, "/publications/fm-3-0")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	for _, want := range []string{
		"Record Details for FM 3-0",
		"Pub/Form Number",
		">PDF</a>",
		">EPUB</a>",
		">HTML</a>",
		"Authoritative external repository",
		"CAC required",
		`data-print-record`,
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("response does not contain %q", want)
		}
	}
	if strings.Contains(response.Body.String(), `data-publication-sidebar`) {
		t.Error("detail unexpectedly renders publication viewer")
	}
}

func TestPublicationsRedirectsToBrowse(t *testing.T) {
	response := detailRequest(t, publicationRepositoryStub{}, "/publications?type=tm&range=1-8-9&sort=date")
	if response.Code != http.StatusPermanentRedirect {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusPermanentRedirect)
	}
	if location := response.Header().Get("Location"); location != "/browse?kind=publication" {
		t.Errorf("Location = %q, want /browse?kind=publication", location)
	}
}

func TestPublicationDetailReturnsToBrowse(t *testing.T) {
	response := detailRequest(t, publicationRepositoryStub{document: detailDocument()}, "/publications/fm-3-0?return=%2Fbrowse%3Ftype%3Dfm")
	if !strings.Contains(response.Body.String(), `href="/browse?type=fm"`) || !strings.Contains(response.Body.String(), "Back to Browse") {
		t.Error("publication detail does not render validated Browse return link")
	}
	response = detailRequest(t, publicationRepositoryStub{document: detailDocument()}, "/publications/fm-3-0?return=https%3A%2F%2Fevil.example")
	if strings.Contains(response.Body.String(), "evil.example") {
		t.Error("publication detail accepted external return URL")
	}
}

func TestPublicationDetailMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "not found", err: catalog.ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "unexpected", err: errors.New("repository unavailable"), wantStatus: http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := detailRequest(t, publicationRepositoryStub{err: test.err}, "/publications/fm-3-0")
			if response.Code != test.wantStatus {
				t.Errorf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if strings.Contains(response.Body.String(), "repository unavailable") {
				t.Error("response exposes the internal error")
			}
		})
	}
}

func TestPublicationDownloadResolvesAndStreamsProduct(t *testing.T) {
	resolver := &downloadResolverStub{product: download.Product{ID: "42", Format: "pdf", BlobKey: "army-publications/PUB/FM/FM-3-0/FM-3-0.pdf"}}
	service := download.NewService(downloadSourceStub{file: download.File{
		Body: io.NopCloser(bytes.NewBufferString("pdf")), Name: "FM-3-0.pdf", ContentType: "application/pdf", ContentLength: 3,
	}})
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), catalog.NewService(publicationRepositoryStub{}), DownloadDependencies{Resolver: resolver, Service: service})
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/publications/fm-3-0/download/pdf?product=42", nil))
	if response.Code != http.StatusOK || response.Body.String() != "pdf" {
		t.Fatalf("response = %d %q, want 200 PDF body", response.Code, response.Body.String())
	}
	if resolver.itemID != "fm-3-0" || resolver.format != "pdf" || resolver.productID != "42" {
		t.Errorf("resolver request = (%q, %q, %q)", resolver.itemID, resolver.format, resolver.productID)
	}
	if got := response.Header().Get("Content-Disposition"); got != `attachment; filename=FM-3-0.pdf` {
		t.Errorf("Content-Disposition = %q", got)
	}
}

func TestNewDetailViewDoesNotInferViewerAvailability(t *testing.T) {
	document := detailDocument()
	view := NewDetailView(document)
	if view.Publication.ViewerAvailable {
		t.Error("metadata detail inferred viewer availability from document content")
	}
}

func TestEnablePDFViewerRequiresApprovedLocalProduct(t *testing.T) {
	tests := []struct {
		name    string
		product models.Product
		want    bool
	}{
		{name: "local PDF", product: models.Product{ID: "pdf", Format: "PDF", BlobKey: "publication.pdf", Available: true}, want: true},
		{name: "downloadable CAC-marked PDF", product: models.Product{ID: "pdf", Format: "PDF", BlobKey: "publication.pdf", Available: true, CACRestricted: true}, want: true},
		{name: "external", product: models.Product{ID: "pdf", Format: "PDF", BlobKey: "publication.pdf", Available: true, External: true}},
		{name: "missing blob", product: models.Product{ID: "pdf", Format: "PDF", Available: true}},
		{name: "EPUB", product: models.Product{ID: "epub", Format: "EPUB", BlobKey: "publication.epub", Available: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			view := EnablePDFViewer(PublicationView{ID: "fm-3-0", Products: []models.Product{test.product}})
			if view.PDFViewerAvailable != test.want {
				t.Errorf("PDFViewerAvailable = %t, want %t", view.PDFViewerAvailable, test.want)
			}
			if test.want && (view.PDFViewerPath != "/publications/fm-3-0/viewer/pdf" || view.PDFProductID != "pdf") {
				t.Errorf("PDF viewer = (%q, %q)", view.PDFViewerPath, view.PDFProductID)
			}
		})
	}
}

func TestEnableProductDownloadsDisablesLocalProductWithoutBlobKey(t *testing.T) {
	publication := EnableProductDownloads(PublicationView{ID: "fm-3-0", Products: []models.Product{{
		ID: "pdf", Format: "PDF", URL: "/epubs/DR_pubs/DR_a/fm3_0.pdf", Available: true,
	}}})
	product := publication.Products[0]
	if product.Available || product.URL != "" {
		t.Errorf("product = %+v, want unavailable without fallback URL", product)
	}
}

func TestNewDetailViewRendersMetadataOnlyPublication(t *testing.T) {
	document := models.PublicationDocument{Publication: models.Publication{
		ID:                    "ar-25-50",
		PublicationNumber:     "AR 25-50",
		Title:                 "Preparing and Managing Correspondence",
		Category:              "Army Regulation",
		Proponent:             "AASA",
		PIN:                   "123456",
		LifecycleStatus:       models.LifecycleCurrent,
		DistributionStatement: "Approved for public release",
		Products:              []models.Product{{Label: "Download PDF", Format: "PDF", URL: "epubs/ar-25-50.pdf", Available: true}},
	}}

	view := NewDetailView(document)
	if view.Publication.Number != "AR 25-50" || view.Publication.Proponent != "AASA" || view.Publication.Status != "Active" {
		t.Errorf("metadata-only view = %+v, want canonical publication metadata", view.Publication)
	}
	if view.Publication.ViewerAvailable {
		t.Error("metadata-only publication unexpectedly offers viewer content")
	}
	if len(view.Publication.Products) != 1 || view.Publication.Products[0].URL != "epubs/ar-25-50.pdf" {
		t.Errorf("products = %+v, want canonical download metadata", view.Publication.Products)
	}
}

func detailRequest(t *testing.T, repository publicationRepositoryStub, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	RegisterRoutes(
		mux,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		catalog.NewService(repository),
	)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	return response
}

func detailDocument() models.PublicationDocument {
	return models.PublicationDocument{
		Publication: models.Publication{
			ID:                "fm-3-0",
			PublicationNumber: "FM 3-0",
			Title:             "Operations",
			Category:          "Field Manual",
			ViewerAvailable:   true,
			Products: []models.Product{
				{ID: "pdf", Label: "Download PDF", Format: "PDF", URL: "https://example.test/publication.pdf", BlobKey: "army-publications/PUB/FM/FM-3-0/FM-3-0.pdf", Available: true},
				{ID: "epub", Label: "Download EPUB", Format: "EPUB", URL: "https://example.test/publication.epub", BlobKey: "army-publications/PUB/FM/FM-3-0/FM-3-0.epub", Available: true},
				{Label: "Open web publication", Format: "HTML", URL: "https://example.test/publication.html", Available: true},
			},
		},
		ContentNodes: []models.ContentNode{{ID: "node", LogicalID: "introduction", Kind: models.NodeKindChapter, Sequence: 1}},
	}
}
