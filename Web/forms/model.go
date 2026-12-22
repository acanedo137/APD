package forms

import (
	"strings"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
)

// DetailView contains presentation data for one canonical form record.
type DetailView struct {
	PageTitle       string
	CategoryLabel   string
	Form            models.Form
	StatusClass     string
	BrowseReturnURL string
}

// EnableProductDownloads rewrites eligible local product URLs to proxy routes.
func (view DetailView) EnableProductDownloads() DetailView {
	view.Form.Products = formProducts(view.Form)
	return view
}

// NewDetailView maps a canonical form record to the stable state required by
// the detail template.
func NewDetailView(form models.Form) DetailView {
	statusClass := "border-green-50 bg-green-5 text-green-80"
	if form.Status != "Active" {
		statusClass = "border-gold-40 bg-gold-10 text-gray-90"
	}

	categoryLabel := "DA Form"
	switch form.Category {
	case models.FormCategoryLabel:
		categoryLabel = "DA Label"
	case models.FormCategoryPoster:
		categoryLabel = "DA Poster"
	}

	return DetailView{
		PageTitle:     form.Number + " - " + form.Title,
		CategoryLabel: categoryLabel,
		Form:          form,
		StatusClass:   statusClass,
	}
}

func formProducts(form models.Form) []models.Product {
	products := append([]models.Product(nil), form.Products...)
	for index := range products {
		if !products[index].Available || products[index].External {
			continue
		}
		products[index].Available = false
		products[index].URL = ""
		if products[index].ID == "" || products[index].BlobKey == "" {
			continue
		}
		format := strings.ToLower(products[index].Format)
		if format == "pdf-f" {
			format = "pdf"
		}
		if format == "pdf" || format == "epub" {
			products[index].URL = navigation.FormDownloadPath(form.ID, format, products[index].ID)
			products[index].Available = true
		}
	}
	return products
}
