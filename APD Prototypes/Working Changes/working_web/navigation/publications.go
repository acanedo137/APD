package navigation

import (
	"net/url"
	"strconv"
	"strings"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

// PublicationPath returns the canonical detail URL path for a publication.
func PublicationPath(id models.PublicationID) string {
	return "/publications/" + url.PathEscape(string(id))
}

// PublicationDownloadPath returns the product download path for a publication.
func PublicationDownloadPath(id models.PublicationID, format, productID string) string {
	values := url.Values{}
	if productID != "" {
		values.Set("product", productID)
	}
	path := PublicationPath(id) + "/download/" + url.PathEscape(format)
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return path
}

// PublicationViewerPath returns the web reader URL for a publication.
func PublicationViewerPath(id models.PublicationID) string {
	return PublicationPath(id) + "/viewer"
}

// MaxPDFFindRunes is the maximum number of Unicode code points (runes)
// preserved in a normalized `?find=` query parameter.
const MaxPDFFindRunes = 200

// NormalizePDFFindQuery collapses Unicode whitespace and caps the query at
// MaxPDFFindRunes Unicode code points (runes).
func NormalizePDFFindQuery(raw string) string {
	normalized := strings.Join(strings.Fields(raw), " ")
	if normalized == "" {
		return ""
	}
	runes := []rune(normalized)
	if len(runes) > MaxPDFFindRunes {
		return strings.TrimSpace(string(runes[:MaxPDFFindRunes]))
	}
	return normalized
}

// PDFViewerOptions configures optional query parameters for the integrated PDF
// reader URL.
type PDFViewerOptions struct {
	// Page is the 1-based initial page number. Values <= 1 are omitted.
	Page int
	// Reader enables full-viewport reader view when true.
	Reader bool
	// Find pre-populates and runs an in-document search when non-empty.
	Find string
	// ProductID selects a catalog-approved PDF product when non-empty.
	ProductID string
}

// PublicationPDFViewerPath returns the integrated PDF reader URL.
func PublicationPDFViewerPath(id models.PublicationID) string {
	return PublicationViewerPath(id) + "/pdf"
}

// PublicationPDFViewerURL returns the integrated PDF reader URL with optional
// page, reader view, and find query parameters encoded.
func PublicationPDFViewerURL(id models.PublicationID, options PDFViewerOptions) string {
	values := url.Values{}
	if options.Page > 1 {
		values.Set("page", strconv.Itoa(options.Page))
	}
	if options.Reader {
		values.Set("reader", "1")
	}
	if find := NormalizePDFFindQuery(options.Find); find != "" {
		values.Set("find", find)
	}
	if options.ProductID != "" {
		values.Set("product", options.ProductID)
	}
	path := PublicationPDFViewerPath(id)
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return path
}

// PublicationPDFSourcePath returns the same-origin PDF source URL used by the
// integrated reader.
func PublicationPDFSourcePath(id models.PublicationID, productID string) string {
	values := url.Values{}
	if productID != "" {
		values.Set("product", productID)
	}
	path := PublicationPDFViewerPath(id) + "/source"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return path
}

// ContentNodePath returns the stable viewer URL for a logical content node.
// The existing /parts path remains part of the public URL contract.
func ContentNodePath(
	publicationID models.PublicationID,
	nodeID models.LogicalNodeID,
) string {
	return PublicationViewerPath(publicationID) +
		"/" +
		url.PathEscape(string(nodeID))
}
