package officialdocs

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/officialdocs"
)

type serviceStub struct {
	documents []models.StrategicDocument
	document  models.StrategicDocument
	err       error
}

func (stub serviceStub) ListStrategicDocuments(context.Context) ([]models.StrategicDocument, error) {
	return stub.documents, stub.err
}

func (stub serviceStub) GetStrategicDocument(context.Context, string) (models.StrategicDocument, error) {
	return stub.document, stub.err
}

func (stub serviceStub) ListGuidance(context.Context) ([]models.Guidance, error) {
	if stub.err != nil {
		return nil, stub.err
	}
	return []models.Guidance{{ID: "doa", Category: officialdocs.GuidanceDoAEA, Title: "Executive Agent Memorandum", Date: "2025-05-20", Signatory: "Secretary of the Army", ProponentID: "sa", Proponent: "Secretary of the Army", Product: models.Product{Label: "Open memorandum", Format: "PDF", URL: "https://example.mil/restricted", Available: true, External: true, CACRestricted: true}}}, nil
}

func TestStrategicDocumentRoutesRenderCollectionAndDetail(t *testing.T) {
	document := models.StrategicDocument{ID: "army-strategy", Number: "ARMY STRATEGY", Title: "<Future Force>", Date: "2025-06-01", Organization: "HQDA", Status: "Current", Summary: "Sets Army priorities.", Products: []models.Product{{Label: "Download", Format: "PDF", URL: "https://example.mil/strategy.pdf", Available: true, External: true}}}
	handler := testHandler(serviceStub{documents: []models.StrategicDocument{document}, document: document})
	tests := []struct {
		path string
		want []string
	}{
		{path: "/strategic_documents", want: []string{"Strategic Documents", "ARMY STRATEGY", "HQDA"}},
		{path: "/strategic_documents/army-strategy", want: []string{"Strategic Documents", "Record Details for ARMY STRATEGY", "Pub/Form Number", "Pub/Form Date", "Pub/Form Title", "Pub/Form Proponent", "Pub/Form Status", "&lt;Future Force&gt;", "Sets Army priorities.", "Authoritative external repository", "Download (PDF)", "Print record"}},
	}
	for _, test := range tests {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d", test.path, response.Code)
		}
		for _, want := range test.want {
			if !strings.Contains(response.Body.String(), want) {
				t.Errorf("%s missing %q", test.path, want)
			}
		}
	}
}

func TestStrategicDocumentErrorsUseSharedPages(t *testing.T) {
	tests := []struct {
		err    error
		status int
		want   string
	}{
		{err: officialdocs.ErrNotFound, status: http.StatusNotFound, want: "Strategic document not found"},
		{err: errors.New("offline"), status: http.StatusInternalServerError, want: "temporarily unavailable"},
	}
	for _, test := range tests {
		response := httptest.NewRecorder()
		testHandler(serviceStub{err: test.err}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/strategic_documents/missing", nil))
		if response.Code != test.status || !strings.Contains(response.Body.String(), test.want) {
			t.Errorf("response = %d %q", response.Code, response.Body.String())
		}
	}
}

func testHandler(repository officialdocs.Repository) http.Handler {
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), officialdocs.NewService(repository), false)
	return mux
}

func TestGuidanceRendersNoAccessAndDevelopmentPreview(t *testing.T) {
	for _, test := range []struct {
		access bool
		want   string
		omit   string
	}{{false, "Access is unavailable", `href="https://example.mil/restricted"`}, {true, "Development access preview", "Access is unavailable"}} {
		mux := http.NewServeMux()
		RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), officialdocs.NewService(serviceStub{}), test.access)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/resources/guidance?category=doa_ea", nil))
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), test.want) || (test.omit != "" && strings.Contains(response.Body.String(), test.omit)) {
			t.Errorf("access=%v response=%d %q", test.access, response.Code, response.Body.String())
		}
	}
}

func TestGuidanceRejectsInvalidCategory(t *testing.T) {
	response := httptest.NewRecorder()
	testHandler(serviceStub{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/resources/guidance?category=unknown", nil))
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "Check the selected guidance category") {
		t.Errorf("response=%d %q", response.Code, response.Body.String())
	}
}
