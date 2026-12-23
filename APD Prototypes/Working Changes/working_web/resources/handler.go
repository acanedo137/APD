package resources

import (
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/resources"
	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
)

type handler struct {
	logger  *slog.Logger
	service *resources.Service
}

// RegisterRoutes registers editorial resource, release, RSS, and ABCA routes.
// The catch-all resource slug route is registered last so explicit release and
// directory paths remain distinct feature endpoints.
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger, service *resources.Service) {
	handler := &handler{logger: logger, service: service}
	mux.HandleFunc("GET /resources", handler.index)
	mux.HandleFunc("GET /resources/releases", handler.releases)
	mux.HandleFunc("GET /resources/releases/feed.xml", handler.feed)
	mux.HandleFunc("GET /resources/releases/rss_help", handler.rssHelp)
	mux.HandleFunc("GET /resources/releases/{releaseID}", handler.release)
	mux.HandleFunc("GET /resources/abca", handler.abca)
	mux.HandleFunc("GET /resources/abca.csv", handler.abcaCSV)
	mux.HandleFunc("GET /resources/{slug...}", handler.page)
}

func (handler *handler) rssHelp(writer http.ResponseWriter, request *http.Request) {
	page, err := handler.service.GetPage(request.Context(), "releases/rss_help")
	if err != nil {
		handler.failure(writer, request, "RSS instructions temporarily unavailable", err)
		return
	}
	handler.render(writer, request, http.StatusOK, ResourcePage(page))
}

func (handler *handler) index(writer http.ResponseWriter, request *http.Request) {
	pages, err := handler.service.ListPages(request.Context())
	if err != nil {
		handler.failure(writer, request, "Resources temporarily unavailable", err)
		return
	}
	handler.render(writer, request, http.StatusOK, Index(pages))
}

func (handler *handler) page(writer http.ResponseWriter, request *http.Request) {
	page, err := handler.service.GetPage(request.Context(), request.PathValue("slug"))
	if errors.Is(err, resources.ErrNotFound) {
		handler.renderError(writer, request, http.StatusNotFound, "Resource not found", "The requested resource could not be found. Browse the resources index to locate available guidance.")
		return
	}
	if err != nil {
		handler.failure(writer, request, "Resources temporarily unavailable", err)
		return
	}
	handler.render(writer, request, http.StatusOK, ResourcePage(page))
}

func (handler *handler) releases(writer http.ResponseWriter, request *http.Request) {
	releases, err := handler.service.ListReleases(request.Context())
	if err != nil {
		handler.failure(writer, request, "Release activity temporarily unavailable", err)
		return
	}
	handler.render(writer, request, http.StatusOK, Releases(releases))
}

func (handler *handler) release(writer http.ResponseWriter, request *http.Request) {
	release, err := handler.service.GetRelease(request.Context(), request.PathValue("releaseID"))
	if errors.Is(err, resources.ErrNotFound) {
		handler.renderError(writer, request, http.StatusNotFound, "Release not found", "The requested release issue could not be found.")
		return
	}
	if err != nil {
		handler.failure(writer, request, "Release activity temporarily unavailable", err)
		return
	}
	handler.render(writer, request, http.StatusOK, Release(release))
}

func (handler *handler) abca(writer http.ResponseWriter, request *http.Request) {
	query, err := parseABCAQuery(request)
	if err != nil {
		handler.render(writer, request, http.StatusBadRequest, ABCAPage(query, resources.ABCAPage{}, "Check the search, sort, and page values, then try again."))
		return
	}
	page, err := handler.service.SearchABCA(request.Context(), query)
	if err != nil {
		if errors.Is(err, resources.ErrInvalidQuery) {
			handler.render(writer, request, http.StatusBadRequest, ABCAPage(query, resources.ABCAPage{}, "Check the search, sort, and page values, then try again."))
			return
		}
		handler.failure(writer, request, "ABCA directory temporarily unavailable", err)
		return
	}
	handler.render(writer, request, http.StatusOK, ABCAPage(query, page, ""))
}

func (handler *handler) abcaCSV(writer http.ResponseWriter, request *http.Request) {
	query, err := parseABCAQuery(request)
	if err != nil {
		http.Error(writer, "Invalid ABCA query", http.StatusBadRequest)
		return
	}
	items, err := handler.service.ExportABCA(request.Context(), query)
	if err != nil {
		if errors.Is(err, resources.ErrInvalidQuery) {
			http.Error(writer, "Invalid ABCA query", http.StatusBadRequest)
			return
		}
		handler.failure(writer, request, "ABCA directory temporarily unavailable", err)
		return
	}
	writer.Header().Set("Content-Type", "text/csv; charset=utf-8")
	writer.Header().Set("Content-Disposition", `attachment; filename="abca.csv"`)
	csvWriter := csv.NewWriter(writer)
	_ = csvWriter.Write([]string{"ABCA", "Description"})
	for _, item := range items {
		// TODO(bobby): Neutralize spreadsheet-formula prefixes before ABCA data
		// becomes administratively editable or is sourced from untrusted input.
		_ = csvWriter.Write([]string{item.Term, item.Description})
	}
	csvWriter.Flush()
}

func (handler *handler) feed(writer http.ResponseWriter, request *http.Request) {
	releases, err := handler.service.ListReleases(request.Context())
	if err != nil {
		handler.failure(writer, request, "Release activity temporarily unavailable", err)
		return
	}
	// TODO(bobby): The feed currently emits relative links such as
	// "/resources/releases/2026-10-23". Browsers resolve those against the
	// current site, but external RSS readers have no guaranteed base URL and may
	// treat them as broken. Add a validated canonical public HTTPS origin to
	// process configuration, build absolute channel and item links from it, and
	// test the configured-origin contract before advertising this feed externally.
	// Bottom line, this feature doesn't work yet and still remains in AI-generated,
	// unvalidated state. Remvoe comment when fixed.
	feed := rss{Version: "2.0", Channel: rssChannel{Title: "ArmyPubs Release Activity", Link: "/resources/releases", Description: "Latest Army publication and form release activity", TTL: 720}}
	for _, release := range releases {
		feed.Channel.Items = append(feed.Channel.Items, rssItem{Title: release.Title, Link: "/resources/releases/" + release.ID, GUID: release.ID, PubDate: rssDate(release.Date), Description: fmt.Sprintf("%d publishing actions", len(release.Actions))})
	}
	writer.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	encoder := xml.NewEncoder(writer)
	encoder.Indent("", "  ")
	if err := encoder.EncodeToken(xml.ProcInst{Target: "xml", Inst: []byte(`version="1.0" encoding="UTF-8"`)}); err != nil {
		handler.failure(writer, request, "Release activity temporarily unavailable", err)
		return
	}
	if err := encoder.Encode(feed); err != nil {
		handler.logger.ErrorContext(request.Context(), "encode release feed", "error", err)
	}
}

type rss struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}
type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	TTL         int       `xml:"ttl"`
	Items       []rssItem `xml:"item"`
}
type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

func rssDate(value string) string {
	parsed, _ := time.Parse(time.DateOnly, value)
	return parsed.Format(time.RFC1123Z)
}

// parseABCAQuery normalizes the URL parameters shared by the HTML directory
// and CSV export.
func parseABCAQuery(request *http.Request) (resources.ABCAQuery, error) {
	query := resources.ABCAQuery{
		Term:        strings.TrimSpace(request.URL.Query().Get("term")),
		Description: strings.TrimSpace(request.URL.Query().Get("description")),
		Sort:        strings.TrimSpace(request.URL.Query().Get("sort")),
		Page:        1,
	}
	if query.Sort == "" {
		query.Sort = "term"
	}
	page, err := common.PageNumber(request.URL.Query().Get("page"))
	if err != nil {
		return query, err
	}
	query.Page = page
	return query, nil
}

func (handler *handler) render(writer http.ResponseWriter, request *http.Request, status int, component templ.Component) {
	common.RenderResponse(writer, request, handler.logger, component, common.RenderOptions{Status: status, Renderer: "resources.Page"})
}

func (handler *handler) renderError(writer http.ResponseWriter, request *http.Request, status int, heading, message string) {
	common.RenderErrorPage(writer, request, handler.logger, status, heading, message)
}

func (handler *handler) failure(writer http.ResponseWriter, request *http.Request, heading string, err error) {
	handler.logger.ErrorContext(request.Context(), "load resources", "error", err)
	handler.renderError(writer, request, http.StatusInternalServerError, heading, "This information cannot be displayed right now. Try again later.")
}

func abcaURL(query resources.ABCAQuery, page int, csv bool) string {
	values := url.Values{}
	common.SetQueryValue(values, "term", query.Term)
	common.SetQueryValue(values, "description", query.Description)
	values.Set("sort", query.Sort)
	if page > 1 {
		values.Set("page", strconv.Itoa(page))
	}
	path := "/resources/abca"
	if csv {
		path += ".csv"
	}
	return path + "?" + values.Encode()
}
