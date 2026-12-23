package publications

import (
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

func TestNewPublicationViewIncludesCatalogProducts(t *testing.T) {
	document := models.PublicationDocument{
		Publication: models.Publication{
			ID:                "ar-25-50",
			PublicationNumber: "AR 25-50",
			Title:             "Preparing and Managing Correspondence",
			Products: []models.Product{
				{Label: "Download PDF", Format: "PDF", URL: "/epubs/ar-25-50.pdf", Available: true},
				{Label: "Download EPUB", Format: "EPUB", URL: "/epubs/ar-25-50.epub", Available: true},
				{Label: "Open web publication", Format: "HTML", URL: "/epubs/ar-25-50.html", Available: true},
			},
		},
	}

	view := NewPublicationView(document)
	if len(view.Products) != 3 {
		t.Fatalf("len(view.Products) = %d, want 3: %+v", len(view.Products), view.Products)
	}
	if view.Products[0].Format != "PDF" || view.Products[1].Format != "EPUB" || view.Products[2].Format != "HTML" {
		t.Errorf("view.Products = %+v, want PDF, EPUB, and HTML products", view.Products)
	}
}
