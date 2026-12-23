package productdownload

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/download"
)

func TestWriteUsesApprovedContentTypes(t *testing.T) {
	for _, test := range []struct {
		name string
		file string
		want string
	}{
		{name: "PDF", file: "publication.pdf", want: "application/pdf"},
		{name: "EPUB", file: "publication.epub", want: "application/epub+zip"},
		{name: "unknown", file: "publication.bin", want: "application/octet-stream"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			err := Write(response, download.File{
				Body:        io.NopCloser(strings.NewReader("content")),
				Name:        test.file,
				ContentType: "text/plain",
			})
			if err != nil {
				t.Fatalf("Write() error = %v", err)
			}
			if got := response.Header().Get("Content-Type"); got != test.want {
				t.Errorf("Content-Type = %q, want %q", got, test.want)
			}
		})
	}
}

func TestWriteSanitizesFilename(t *testing.T) {
	response := httptest.NewRecorder()
	err := Write(response, download.File{
		Body: io.NopCloser(strings.NewReader("content")),
		Name: "nested\\directory/unsafe\r\nname.pdf",
	})
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if got, want := response.Header().Get("Content-Disposition"), `attachment; filename=unsafename.pdf`; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
}

func TestWriteDerivesContentTypeFromSanitizedFilename(t *testing.T) {
	response := httptest.NewRecorder()
	err := Write(response, download.File{
		Body: io.NopCloser(strings.NewReader("content")),
		Name: "../publication.pdf",
	})
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if got, want := response.Header().Get("Content-Type"), "application/pdf"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	if got, want := response.Header().Get("Content-Disposition"), `attachment; filename=publication.pdf`; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
}

func TestWriteFallsBackForEmptyFilename(t *testing.T) {
	for _, name := range []string{"", ".", ".."} {
		t.Run(name, func(t *testing.T) {
			response := httptest.NewRecorder()
			err := Write(response, download.File{Body: io.NopCloser(strings.NewReader("content")), Name: name})
			if err != nil {
				t.Fatalf("Write() error = %v", err)
			}
			if got, want := response.Header().Get("Content-Disposition"), `attachment; filename=download`; got != want {
				t.Errorf("Content-Disposition = %q, want %q", got, want)
			}
			if got := response.Code; got != http.StatusOK {
				t.Errorf("status = %d, want %d", got, http.StatusOK)
			}
		})
	}
}

func TestWriteInlinePDFForcesPDFContentType(t *testing.T) {
	response := httptest.NewRecorder()
	err := WriteInlinePDF(response, download.File{
		Body:        io.NopCloser(strings.NewReader("content")),
		Name:        "document.bin",
		ContentType: "text/plain",
	})
	if err != nil {
		t.Fatalf("WriteInlinePDF() error = %v", err)
	}
	if got, want := response.Header().Get("Content-Type"), "application/pdf"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	if got, want := response.Header().Get("Content-Disposition"), `inline; filename=document.bin`; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
}
