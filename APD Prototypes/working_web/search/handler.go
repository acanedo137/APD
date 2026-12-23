package search

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	domainsearch "code.cdso.army.mil/ai2c/armypubs/app/internal/search"
	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

const (
	searchPageSize = 10
	// maxSearchPage aligns with Elasticsearch's default 10,000 result window at 10 publications per page.
	maxSearchPage = 1000
)

// PageView contains the presentation state for the search results page.
type PageView struct {
	PageTitle      string                  // PageTitle is the browser page title.
	QueryText      string                  // QueryText is the normalized search query displayed to the user.
	Configured     bool                    // Configured reports whether a search service is available.
	Searched       bool                    // Searched reports whether a non-empty query was submitted.
	Publications   []PublicationResultView // Publications are the results rendered on the current page.
	TotalHits      int                     // TotalHits is the total rendered section citations on the current page.
	Page           int                     // Page is the one-based current search page.
	PreviousURL    string                  // PreviousURL links to the preceding page when one exists.
	NextURL        string                  // NextURL links to the following page when one exists.
	FirstPageURL   string                  // FirstPageURL links to the first page from a later page.
	AtResultLimit  bool                    // AtResultLimit reports whether Page is the maximum supported page.
	EmptyLaterPage bool                    // EmptyLaterPage reports a later page with no rendered publications.
	ErrorMessage   string                  // ErrorMessage is the safe user-facing error text.
}

// PublicationResultView represents one of the top relevant publications with its
// highest-scoring section citations.
type PublicationResultView struct {
	Rank              int            // Rank is the one-based position across search pages.
	PublicationNumber string         // PublicationNumber is the publication's display number.
	Title             string         // Title is the publication's display title.
	PublicationType   string         // PublicationType is the publication's type label.
	IssueDate         string         // IssueDate is the publication's display issue date.
	Status            string         // Status is the publication's display lifecycle status.
	PublicationURL    string         // PublicationURL links to the publication record or browse fallback.
	PDFSourceURL      string         // PDFSourceURL streams the catalog-selected PDF for preview.
	PDFViewerURL      string         // PDFViewerURL opens the catalog-selected PDF viewer.
	Citations         []CitationView // Citations are the matched sections for this publication.
}

// CitationView contains display fields and PDF highlight metadata for one matched passage.
type CitationView struct {
	HeadingPath      string // HeadingPath is the matched section's display hierarchy.
	Label            string // Label is the matched section's display label.
	PagesLabel       string // PagesLabel contains printed page labels from the publication.
	PageNumber       int    // PageNumber is the one-based physical PDF page for the first match span.
	NodeID           string // NodeID is the stable logical node identifier for the matched section.
	Snippet          string // Snippet is the matched passage shown in the result.
	SpansJSON        string // SpansJSON encodes PDF highlight geometry for the citation.
	PDFViewerPageURL string // PDFViewerPageURL opens the selected PDF at PageNumber when available.
}

func (handler *handler) search(writer http.ResponseWriter, request *http.Request) {
	q := strings.TrimSpace(request.URL.Query().Get("q"))
	page, err := searchPage(request.URL.Query())
	if err != nil {
		common.RenderResponse(writer, request, handler.logger, Page(PageView{
			PageTitle:    "Search | Army Publishing Directorate",
			QueryText:    q,
			Configured:   handler.service != nil,
			ErrorMessage: "Invalid search query.",
		}), common.RenderOptions{Status: http.StatusBadRequest, Renderer: "search.Page"})
		return
	}
	view := PageView{
		PageTitle:  "Search | Army Publishing Directorate",
		QueryText:  q,
		Configured: handler.service != nil,
		Page:       page,
	}

	if handler.service == nil || q == "" {
		common.RenderResponse(writer, request, handler.logger, Page(view), common.RenderOptions{
			Status:   http.StatusOK,
			Renderer: "search.Page",
		})
		return
	}

	view.Searched = true
	query := domainsearch.Query{
		Text:  q,
		Match: domainsearch.MatchPartial,
		Sort:  domainsearch.SortRelevance,
		Page:  page,
	}

	resultPage, err := handler.service.SearchPublications(request.Context(), query)
	if err != nil {
		status := http.StatusInternalServerError
		view.ErrorMessage = "Search is temporarily unavailable."
		if errors.Is(err, domainsearch.ErrQueryTooLong) {
			status = http.StatusBadRequest
			view.ErrorMessage = "Search query is too long (maximum 200 characters)."
		} else if errors.Is(err, domainsearch.ErrInvalidQuery) {
			status = http.StatusBadRequest
			view.ErrorMessage = "Invalid search query."
		} else {
			handler.logger.ErrorContext(
				request.Context(),
				"search publications",
				"request_id", requestcontext.RequestID(request.Context()),
				"error", err,
			)
		}
		common.RenderResponse(writer, request, handler.logger, Page(view), common.RenderOptions{
			Status:   status,
			Renderer: "search.Page",
		})
		return
	}

	view.Publications = handler.publicationResults(request.Context(), resultPage.Items, page)
	view.TotalHits = countCitations(view.Publications)
	view.PreviousURL = searchURL(q, page-1)
	if resultPage.HasNext {
		view.NextURL = searchURL(q, page+1)
	}
	if page > 1 {
		view.FirstPageURL = searchURL(q, 1)
		view.EmptyLaterPage = len(view.Publications) == 0
	}
	view.AtResultLimit = page == maxSearchPage

	common.RenderResponse(writer, request, handler.logger, Page(view), common.RenderOptions{
		Status:   http.StatusOK,
		Renderer: "search.Page",
	})
}

func (handler *handler) publicationResults(ctx context.Context, items []domainsearch.PublicationResult, page int) []PublicationResultView {
	results := make([]PublicationResultView, 0, len(items))
	for index, item := range items {
		view := PublicationResultView{
			Rank:              (page-1)*searchPageSize + index + 1,
			PublicationNumber: item.PublicationNumber,
			Title:             item.Title,
			PublicationType:   item.PublicationType,
			IssueDate:         item.IssueDate,
			Status:            item.Status,
			PublicationURL:    fallbackBrowseURL(item.PublicationNumber),
		}
		view = handler.resolvePublication(ctx, item, view)
		for _, citation := range item.Citations {
			view.Citations = append(view.Citations, buildCitationView(citation, view.PDFViewerURL))
		}
		results = append(results, view)
	}
	return results
}

// resolvePublication applies graceful degradation: browse fallback, then a publication
// record link with text-only citations, then the exact catalog-selected PDF for preview.
func (handler *handler) resolvePublication(ctx context.Context, result domainsearch.PublicationResult, view PublicationResultView) PublicationResultView {
	if handler.catalog == nil || result.PublicationID == "" {
		return view
	}
	catalogID := catalogPublicationID(result.PublicationID)
	item, err := handler.catalog.GetPublication(ctx, catalogID)
	if err != nil || item.ID != string(catalogID) {
		return view
	}
	view.PublicationURL = navigation.PublicationPath(catalogID)
	if !handler.pdfEnabled || handler.resolver == nil {
		return view
	}
	product, err := handler.resolver.ResolvePublicationDownload(ctx, item.ID, "pdf", "")
	if err != nil || product.ID == "" || !models.HasEligibleInlinePDF(item.Products, product.ID) {
		return view
	}
	// Search indexing and the catalog-selected PDF product are externally kept in sync.
	// The selected eligible product is therefore used for both citation previews and viewer links.
	view.PDFSourceURL = navigation.PublicationPDFSourcePath(catalogID, product.ID)
	view.PDFViewerURL = navigation.PublicationPDFViewerURL(catalogID, navigation.PDFViewerOptions{ProductID: product.ID})
	return view
}

func catalogPublicationID(searchID models.PublicationID) models.PublicationID {
	const indexedPrefix = "pub-"

	id := string(searchID)
	if !strings.HasPrefix(id, indexedPrefix) || len(id) == len(indexedPrefix) {
		return searchID
	}
	for _, r := range id[len(indexedPrefix):] {
		if r < '0' || r > '9' {
			return searchID
		}
	}
	// ETL indexes ePUBS publications as pub-<pub_id>; catalog_item_view stores
	// the same source ID as bare pub_id::text.
	return models.PublicationID(id[len(indexedPrefix):])
}

// buildCitationView converts a search citation into renderable display and preview data,
// including its zero-based PageIndex as a one-based PageNumber.
func buildCitationView(item domainsearch.Result, pdfViewerURL string) CitationView {
	pagesLabel := ""
	if len(item.Pages) == 1 {
		pagesLabel = "p. " + item.Pages[0]
	} else if len(item.Pages) > 1 {
		pagesLabel = "pp. " + strings.Join(item.Pages, ", ")
	}
	pageNumber := 1
	if len(item.Spans) > 0 && item.Spans[0].PageIndex >= 0 {
		pageNumber = item.Spans[0].PageIndex + 1
	}
	spansJSON := "[]"
	if len(item.Spans) > 0 {
		if raw, err := json.Marshal(item.Spans); err == nil {
			spansJSON = string(raw)
		}
	}
	pdfPageURL := ""
	if pdfViewerURL != "" && len(item.Spans) > 0 && item.Spans[0].PageIndex >= 0 {
		separator := "?"
		if strings.Contains(pdfViewerURL, "?") {
			separator = "&"
		}
		pdfPageURL = fmt.Sprintf("%s%spage=%d", pdfViewerURL, separator, pageNumber)
	}
	return CitationView{
		HeadingPath:      item.HeadingPath,
		Label:            item.Label,
		PagesLabel:       pagesLabel,
		PageNumber:       pageNumber,
		NodeID:           string(item.MatchedNodeID),
		Snippet:          item.Snippet,
		SpansJSON:        spansJSON,
		PDFViewerPageURL: pdfPageURL,
	}
}

func fallbackBrowseURL(publicationNumber string) string {
	if strings.TrimSpace(publicationNumber) == "" {
		return "/browse"
	}
	return "/browse?q=" + url.QueryEscape(publicationNumber)
}

func publicationSummary(pubCount, totalHits int) string {
	pubWord := "publications"
	if pubCount == 1 {
		pubWord = "publication"
	}
	hitWord := "sections"
	if totalHits == 1 {
		hitWord = "section"
	}
	return fmt.Sprintf("%d relevant %s (%d matching %s on this page)", pubCount, pubWord, totalHits, hitWord)
}

func countCitations(publications []PublicationResultView) int {
	count := 0
	for _, publication := range publications {
		count += len(publication.Citations)
	}
	return count
}

func searchPage(values url.Values) (int, error) {
	raw, ok := values["page"]
	if !ok {
		return 1, nil
	}
	if len(raw) != 1 || raw[0] == "" {
		return 0, errors.New("invalid page")
	}
	page, err := strconv.Atoi(raw[0])
	if err != nil || page < 1 || page > maxSearchPage {
		return 0, errors.New("invalid page")
	}
	return page, nil
}

func searchURL(query string, page int) string {
	if page < 1 {
		return ""
	}
	values := url.Values{"q": {query}}
	if page > 1 {
		values.Set("page", strconv.Itoa(page))
	}
	return "/search?" + values.Encode()
}
