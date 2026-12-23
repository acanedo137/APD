package forms

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
)

type formDownloadResolverStub struct {
	product   download.Product
	itemID    string
	format    string
	productID string
}

func (stub *formDownloadResolverStub) ResolvePublicationDownload(context.Context, string, string, string) (download.Product, error) {
	return download.Product{}, download.ErrNotFound
}

func (stub *formDownloadResolverStub) ResolveFormDownload(_ context.Context, itemID, format, productID string) (download.Product, error) {
	stub.itemID, stub.format, stub.productID = itemID, format, productID
	return stub.product, nil
}

type formDownloadSourceStub struct{}

func (formDownloadSourceStub) Open(context.Context, download.Product) (download.File, error) {
	return download.File{Body: io.NopCloser(bytes.NewBufferString("form")), Name: "DA-FORM-1.pdf", ContentType: "application/pdf", ContentLength: 4}, nil
}

func TestFormDownloadResolvesAndStreamsProduct(t *testing.T) {
	resolver := &formDownloadResolverStub{product: download.Product{ID: "9", Format: "pdf", BlobKey: "army-publications/FORM/DA_FORM/DA-FORM-1/DA-FORM-1.pdf"}}
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), catalog.NewService(catalogRepositoryStub{}), DownloadDependencies{
		Resolver: resolver,
		Service:  download.NewService(formDownloadSourceStub{}),
	})
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/forms/da-form-1/download/pdf?product=9", nil))
	if response.Code != http.StatusOK || response.Body.String() != "form" {
		t.Fatalf("response = %d %q, want 200 form body", response.Code, response.Body.String())
	}
	if resolver.itemID != "da-form-1" || resolver.format != "pdf" || resolver.productID != "9" {
		t.Errorf("resolver request = (%q, %q, %q)", resolver.itemID, resolver.format, resolver.productID)
	}
}
