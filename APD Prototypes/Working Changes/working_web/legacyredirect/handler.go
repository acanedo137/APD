package legacyredirect

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	domainlegacyredirect "code.cdso.army.mil/ai2c/armypubs/app/internal/legacyredirect"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
)

var (
	publicationNumberPattern = regexp.MustCompile(`^[A-Z0-9 .-]+$`)
	legacyProductPathPattern = regexp.MustCompile(`^/(epubs/dr_pubs|pub/eforms)/dr_[a-f]/[^\\?#]+\.(pdf|epub)$`)
)

// New returns a handler that redirects recognized legacy paths and delegates all others.
func New(logger *slog.Logger, resolver domainlegacyredirect.Resolver, fallback http.HandlerFunc) http.HandlerFunc {
	routes := make(map[string]Route, len(staticRoutes))

	// Check for static route first
	for _, route := range staticRoutes {
		routes[route.Path] = route
	}

	// Otherwise delegate to a dynamic resolver
	return func(writer http.ResponseWriter, request *http.Request) {
		requestPath := strings.ToLower(request.URL.Path)
		if route, ok := routes[requestPath]; ok {
			if route.Target == "" {
				logUnimplemented(logger, request, route.Reason)
				fallback(writer, request)
				return
			}
			redirect(writer, request, route.Target, route.Status)
			return
		}
		switch requestPath {
		case detailsPath, detailsPrinterPath:
			handleDetails(writer, request, logger, resolver, fallback)
		case contentSearchPath:
			handleContentSearch(writer, request)
		case crrdPubPath:
			handleLatestPDF(writer, request, logger, resolver, fallback, false)
		case igPubPath:
			handleLatestPDF(writer, request, logger, resolver, fallback, true)
		default:
			if strings.HasPrefix(requestPath, "/epubs/dr_pubs/") || strings.HasPrefix(requestPath, "/pub/eforms/") {
				handleProductPath(writer, request, logger, resolver, fallback, requestPath)
				return
			}
			fallback(writer, request)
		}
	}
}

func handleDetails(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, resolver domainlegacyredirect.Resolver, fallback http.HandlerFunc) {
	id := strings.TrimSpace(queryParamFold(request.URL.Query(), "pub_id"))
	if id == "" || resolver == nil {
		fallback(writer, request)
		return
	}
	ref, err := resolver.ResolveCatalogItemByID(request.Context(), id)
	if handleResolverError(writer, request, logger, fallback, err) {
		return
	}
	redirect(writer, request, itemPath(ref.Kind, ref.ID), http.StatusPermanentRedirect)
}

func handleContentSearch(writer http.ResponseWriter, request *http.Request) {
	query := normalizeSearchQuery(queryParamFold(request.URL.Query(), "q"))
	values := url.Values{}
	if query != "" {
		values.Set("q", query)
	}
	target := "/search"
	if encoded := values.Encode(); encoded != "" {
		target += "?" + encoded
	}
	status := http.StatusPermanentRedirect
	for _, key := range []string{"em", "ptype", "prop", "ff"} {
		value := strings.TrimSpace(queryParamFold(request.URL.Query(), key))
		if value != "" && value != "0" && !strings.EqualFold(value, "false") {
			// These filters are intentionally dropped because canonical Search does not support them yet.
			// TODO: Undo the drop once we add that functionality
			status = http.StatusTemporaryRedirect
			break
		}
	}
	redirect(writer, request, target, status)
}

func handleLatestPDF(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, resolver domainlegacyredirect.Resolver, fallback http.HandlerFunc, inspector bool) {
	if inspector {
		rtype := strings.ToLower(strings.TrimSpace(queryParamFold(request.URL.Query(), "rtype")))
		if rtype == "pdate" {
			// TODO: Remove this block after pdate query is added
			logUnimplemented(logger, request, "igpub_pdate_not_implemented")
			fallback(writer, request)
			return
		}
		if rtype != "pdf" {
			fallback(writer, request)
			return
		}
	}
	number := strings.ToUpper(strings.TrimSpace(queryParamFold(request.URL.Query(), "pnum")))
	if !validPublicationNumber(number) || inspector && !validInspectorNumber(number) || resolver == nil {
		fallback(writer, request)
		return
	}
	ref, err := resolver.ResolveLatestPDFByNumber(request.Context(), number)
	if handleResolverError(writer, request, logger, fallback, err) {
		return
	}
	redirect(writer, request, productPath(ref), http.StatusTemporaryRedirect)
}

func handleProductPath(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, resolver domainlegacyredirect.Resolver, fallback http.HandlerFunc, requestPath string) {
	cleanPath := path.Clean(requestPath)
	if cleanPath != requestPath || !legacyProductPathPattern.MatchString(requestPath) || hasDotSegment(request.URL.EscapedPath()) || resolver == nil {
		fallback(writer, request)
		return
	}
	ref, err := resolver.ResolveProductByLegacyPath(request.Context(), cleanPath)
	if handleResolverError(writer, request, logger, fallback, err) {
		return
	}
	redirect(writer, request, productPath(ref), http.StatusPermanentRedirect)
}

func handleResolverError(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, fallback http.HandlerFunc, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, domainlegacyredirect.ErrNotFound) {
		fallback(writer, request)
		return true
	}
	logger.ErrorContext(request.Context(), "legacy redirect lookup failed", "event", "legacy_redirect", "path", request.URL.Path, "error", err)
	common.RenderErrorPage(writer, request, logger, http.StatusInternalServerError, "Page temporarily unavailable", "This legacy ArmyPubs address cannot be resolved right now. Try again later.")
	return true
}

func redirect(writer http.ResponseWriter, request *http.Request, target string, status int) {
	if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") {
		panic("legacy redirect target must be an application-relative path")
	}
	http.Redirect(writer, request, target, status)
}

func itemPath(kind models.CatalogItemKind, id string) string {
	if kind == models.CatalogItemKindForm {
		return navigation.FormPath(id)
	}
	return navigation.PublicationPath(models.PublicationID(id))
}

func productPath(ref domainlegacyredirect.ProductRef) string {
	if ref.Kind == models.CatalogItemKindForm {
		return navigation.FormDownloadPath(ref.ItemID, ref.Format, ref.ProductID)
	}
	return navigation.PublicationDownloadPath(models.PublicationID(ref.ItemID), ref.Format, ref.ProductID)
}

func queryParamFold(values url.Values, key string) string {
	for candidate, value := range values {
		if strings.EqualFold(candidate, key) && len(value) > 0 {
			return value[0]
		}
	}
	return ""
}

func normalizeSearchQuery(value string) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) > 200 {
		runes = runes[:200]
	}
	return string(runes)
}

func validPublicationNumber(value string) bool {
	return len(value) >= 1 && len(value) <= 32 && publicationNumberPattern.MatchString(value)
}

func validInspectorNumber(value string) bool {
	for _, prefix := range []string{"AR ", "PAM ", "DA MEMO ", "ARMY DIR "} {
		if strings.HasPrefix(value, prefix) {
			return true
		}
	}
	return false
}

func hasDotSegment(escapedPath string) bool {
	for _, segment := range strings.Split(strings.ToLower(escapedPath), "/") {
		decoded, err := url.PathUnescape(segment)
		if err != nil || decoded == "." || decoded == ".." {
			return true
		}
	}
	return false
}

func logUnimplemented(logger *slog.Logger, request *http.Request, reason string) {
	logger.InfoContext(request.Context(), "legacy redirect target is not implemented", "event", "legacy_redirect", "outcome", "unimplemented", "path", request.URL.Path, "reason", reason)
}
