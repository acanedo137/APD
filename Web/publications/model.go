package publications

import (
	"strings"
	"time"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
)

// DetailView contains the record presentation for a publication.
type DetailView struct {
	PageTitle       string
	Publication     PublicationView
	BrowseReturnURL string
}

// EnableProductDownloads rewrites eligible local product URLs to proxy routes.
func (view DetailView) EnableProductDownloads() DetailView {
	view.Publication = EnableProductDownloads(view.Publication)
	return view
}

// EnableProductDownloads rewrites eligible local products in publication to
// item-prefixed proxy URLs.
func EnableProductDownloads(publication PublicationView) PublicationView {
	publication.Products = publicationDownloadProducts(publication)
	return publication
}

// EnablePDFViewer marks publication eligible for the integrated PDF reader when
// it has a local PDF product supported by the download proxy. Callers should
// invoke this only when PDF delivery dependencies are configured.
func EnablePDFViewer(publication PublicationView) PublicationView {
	product, ok := localPDFProduct(publication.Products)
	if !ok {
		return publication
	}
	publication.PDFViewerAvailable = true
	publication.PDFViewerPath = navigation.PublicationPDFViewerPath(publication.ID)
	publication.PDFProductID = product.ID
	return publication
}

// PublicationView contains publication-level information shared with the viewer.
type PublicationView struct {
	ID                    models.PublicationID
	Number                string
	Title                 string
	Category              string
	Status                string
	IssueDate             string
	EffectiveDate         string
	ExpirationDate        string
	IDN                   string
	PIN                   string
	Proponent             string
	IssuingHeadquarters   string
	UnitOfIssue           string
	DistributionStatement string
	Summary               string
	ViewerPath            string
	ViewerAvailable       bool
	// PDFViewerPath is the integrated PDF reader URL when PDFViewerAvailable is true.
	PDFViewerPath string
	// PDFViewerAvailable reports whether a catalog-approved local PDF can be opened in the integrated viewer.
	PDFViewerAvailable bool
	// PDFProductID identifies the selected local PDF product passed to the inline source endpoint.
	PDFProductID  string
	Products      []models.Product
	Revisions     []RevisionView
	Relationships []RelationshipView
}

// RevisionView describes one publication revision event.
type RevisionView struct {
	Date string
	Kind string
}

// RelationshipView describes one related publication or external authority.
type RelationshipView struct {
	Kind  string
	Label string
	URL   string
}

// NewDetailView builds a publication record view from catalog metadata.
func NewDetailView(source any) DetailView {
	metadata := publicationMetadata(source)
	publication := NewPublicationView(metadata)
	return DetailView{
		PageTitle:   publication.Number + " - " + publication.Title,
		Publication: publication,
	}
}

// NewPublicationView maps catalog metadata for publication detail pages.
func NewPublicationView(source any) PublicationView {
	publication := publicationMetadata(source)
	return PublicationView{
		ID:                    publication.ID,
		Number:                publication.PublicationNumber,
		Title:                 publication.Title,
		Category:              publication.Category,
		Status:                publication.LifecycleStatus.PublicLabel(),
		IssueDate:             formatDate(publication.IssueDate),
		EffectiveDate:         formatOptionalDate(publication.EffectiveDate),
		ExpirationDate:        formatOptionalDate(publication.ExpirationDate),
		IDN:                   publication.IDN,
		PIN:                   publication.PIN,
		Proponent:             publication.Proponent,
		IssuingHeadquarters:   publication.IssuingHeadquarters,
		UnitOfIssue:           publication.UnitOfIssue,
		DistributionStatement: publication.DistributionStatement,
		Summary:               publication.Summary,
		ViewerPath:            navigation.PublicationViewerPath(publication.ID),
		Products:              publicationProducts(publication),
	}
}

func publicationMetadata(source any) models.Publication {
	switch value := source.(type) {
	case models.Publication:
		return value
	case models.PublicationDocument:
		return value.Publication
	default:
		return models.Publication{}
	}
}

func publicationProducts(publication models.Publication) []models.Product {
	products := append([]models.Product(nil), publication.Products...)
	if len(products) == 0 {
		format := publication.UnitOfIssue
		if format == "" {
			format = "Electronic product"
		}
		products = append(products, models.Product{Label: "Product unavailable", Format: format})
	}
	return products
}

func publicationDownloadProducts(publication PublicationView) []models.Product {
	products := append([]models.Product(nil), publication.Products...)
	for index := range products {
		if format, ok := proxiedFormat(products[index]); ok {
			products[index].URL = navigation.PublicationDownloadPath(publication.ID, format, products[index].ID)
		} else if !products[index].External {
			products[index].Available = false
			products[index].URL = ""
		}
	}
	return products
}

func proxiedFormat(product models.Product) (string, bool) {
	if !product.Available || product.External || product.ID == "" || product.BlobKey == "" {
		return "", false
	}
	switch strings.ToLower(product.Format) {
	case "pdf", "pdf-f":
		return "pdf", true
	case "epub":
		return "epub", true
	default:
		return "", false
	}
}

func localPDFProduct(products []models.Product) (models.Product, bool) {
	for _, product := range products {
		if format, ok := proxiedFormat(product); ok && format == "pdf" {
			return product, true
		}
	}
	return models.Product{}, false
}

func formatOptionalDate(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(time.DateOnly)
}

func formatDate(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.DateOnly)
}
