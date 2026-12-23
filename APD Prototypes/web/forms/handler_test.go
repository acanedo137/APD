package forms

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

type catalogRepositoryStub struct {
	item models.CatalogItem
	err  error
}

func (stub catalogRepositoryStub) List(context.Context, catalog.Query, int) (catalog.Page, error) {
	return catalog.Page{}, stub.err
}

func (stub catalogRepositoryStub) GetItem(context.Context, string) (models.CatalogItem, error) {
	return stub.item, stub.err
}

func TestFormsRedirectsToBrowse(t *testing.T) {
	response := request(t, catalogRepositoryStub{}, "/forms?category=latest&range=4000-4999&page=2")
	if response.Code != http.StatusPermanentRedirect {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusPermanentRedirect)
	}
	if location := response.Header().Get("Location"); location != "/browse?kind=form" {
		t.Errorf("Location = %q, want /browse?kind=form", location)
	}
}

func TestFormRendersCatalogDetail(t *testing.T) {
	response := request(t, catalogRepositoryStub{item: models.CatalogItem{
		ID: "da-form-4856", Kind: models.CatalogItemKindForm, Number: "DA FORM 4856", Title: "Developmental Counseling Form", Type: "da_form", Status: models.CatalogStatusActive, PIN: "051938", ProponentLabel: "T2COM", RawDistribution: "Approved for public release", Products: []models.Product{{Label: "Download fillable PDF", Format: "PDF-F", Available: true}},
	}}, "/forms/da-form-4856")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	for _, want := range []string{"DA FORM 4856", "Developmental Counseling Form", "051938", "Download fillable PDF"} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("body does not contain %q", want)
		}
	}
}

func TestFormReturnsNotFoundForPublicationID(t *testing.T) {
	response := request(t, catalogRepositoryStub{item: models.CatalogItem{
		ID: "ar-1", Kind: models.CatalogItemKindPublication,
	}}, "/forms/ar-1")
	if response.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestFormMapsCatalogErrors(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want int
	}{
		{name: "not found", err: catalog.ErrNotFound, want: http.StatusNotFound},
		{name: "unexpected", err: errors.New("offline"), want: http.StatusInternalServerError},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := request(t, catalogRepositoryStub{err: test.err}, "/forms/missing")
			if response.Code != test.want {
				t.Errorf("status = %d, want %d", response.Code, test.want)
			}
		})
	}
}

func request(t *testing.T, repository catalog.Repository, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), catalog.NewService(repository))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	return response
}
