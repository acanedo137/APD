package navigation

import (
	"net/url"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

func TestPublicationPath(t *testing.T) {
	tests := []struct {
		name string
		id   models.PublicationID
		want string
	}{
		{
			name: "publication",
			id:   "fm-3-0",
			want: "/publications/fm-3-0",
		},
		{
			name: "space is escaped",
			id:   "fm 3-0",
			want: "/publications/fm%203-0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PublicationPath(tt.id); got != tt.want {
				t.Errorf("PublicationPath(%q) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}

func TestContentNodePath(t *testing.T) {
	tests := []struct {
		name          string
		publicationID models.PublicationID
		nodeID        models.LogicalNodeID
		want          string
	}{
		{
			name:          "content node",
			publicationID: "fm-3-0",
			nodeID:        "introduction",
			want:          "/publications/fm-3-0/viewer/introduction",
		},
		{
			name:          "slash is escaped as one segment",
			publicationID: "fm-3-0",
			nodeID:        "chapter/one",
			want:          "/publications/fm-3-0/viewer/chapter%2Fone",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ContentNodePath(tt.publicationID, tt.nodeID); got != tt.want {
				t.Errorf("ContentNodePath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPublicationViewerPath(t *testing.T) {
	if got := PublicationViewerPath("fm-3-0"); got != "/publications/fm-3-0/viewer" {
		t.Errorf("PublicationViewerPath() = %q", got)
	}
}

func TestPublicationPDFPaths(t *testing.T) {
	if got := PublicationPDFViewerPath("fm-3-0"); got != "/publications/fm-3-0/viewer/pdf" {
		t.Errorf("PublicationPDFViewerPath() = %q", got)
	}
	if got := PublicationPDFSourcePath("fm-3-0", "pdf product"); got != "/publications/fm-3-0/viewer/pdf/source?product=pdf+product" {
		t.Errorf("PublicationPDFSourcePath() = %q", got)
	}
}

func TestPublicationPDFViewerURL(t *testing.T) {
	tests := []struct {
		name    string
		id      models.PublicationID
		options PDFViewerOptions
		want    string
	}{
		{
			name: "empty options matches base path",
			id:   "fm-3-0",
			want: "/publications/fm-3-0/viewer/pdf",
		},
		{
			name:    "page 1 is omitted",
			id:      "fm-3-0",
			options: PDFViewerOptions{Page: 1},
			want:    "/publications/fm-3-0/viewer/pdf",
		},
		{
			name:    "page reader and find combined",
			id:      "fm-3-0",
			options: PDFViewerOptions{Page: 14, Reader: true, Find: "multidomain   operations"},
			want:    "/publications/fm-3-0/viewer/pdf?find=multidomain+operations&page=14&reader=1",
		},
		{
			name:    "special characters are query encoded",
			id:      "ar-25-50",
			options: PDFViewerOptions{Find: "A&B = \"100%\""},
			want:    "/publications/ar-25-50/viewer/pdf?find=A%26B+%3D+%22100%25%22",
		},
		{
			name:    "long Unicode find query is capped at 200 runes",
			id:      "ar-25-50",
			options: PDFViewerOptions{Find: "  " + strings.Repeat("é", 215) + "  "},
			want:    "/publications/ar-25-50/viewer/pdf?find=" + url.QueryEscape(strings.Repeat("é", MaxPDFFindRunes)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PublicationPDFViewerURL(tt.id, tt.options); got != tt.want {
				t.Errorf("PublicationPDFViewerURL() = %q, want %q", got, tt.want)
			}
		})
	}
}
