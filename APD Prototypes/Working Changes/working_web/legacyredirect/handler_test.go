package legacyredirect

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	domainlegacyredirect "code.cdso.army.mil/ai2c/armypubs/app/internal/legacyredirect"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

type resolverStub struct {
	item    domainlegacyredirect.ItemRef
	product domainlegacyredirect.ProductRef
	err     error
}

func (stub resolverStub) ResolveCatalogItemByID(context.Context, string) (domainlegacyredirect.ItemRef, error) {
	return stub.item, stub.err
}

func (stub resolverStub) ResolveProductByLegacyPath(context.Context, string) (domainlegacyredirect.ProductRef, error) {
	return stub.product, stub.err
}

func (stub resolverStub) ResolveLatestPDFByNumber(context.Context, string) (domainlegacyredirect.ProductRef, error) {
	return stub.product, stub.err
}

func TestStaticRouteInventory(t *testing.T) {
	if got, want := len(staticRoutes), 114; got != want {
		t.Fatalf("len(staticRoutes) = %d, want %d", got, want)
	}
	seen := make(map[string]bool, 119)
	active, blank := 0, 0
	for _, route := range staticRoutes {
		if route.Path != strings.ToLower(route.Path) || !strings.HasPrefix(route.Path, "/") || !strings.HasSuffix(route.Path, ".aspx") {
			t.Errorf("invalid normalized static route path %q", route.Path)
		}
		if seen[route.Path] {
			t.Errorf("duplicate static route path %q", route.Path)
		}
		seen[route.Path] = true
		if route.Target == "" {
			blank++
		} else {
			active++
		}
	}
	for _, dynamicPath := range dynamicPaths {
		if seen[dynamicPath] {
			t.Errorf("dynamic path %q also appears in static routes", dynamicPath)
		}
		seen[dynamicPath] = true
	}
	if active != 68 || blank != 46 || len(seen) != 119 {
		t.Errorf("inventory = %d active, %d blank, %d total; want 68, 46, 119", active, blank, len(seen))
	}
}

func TestStaticRedirectsAndBrowseTargets(t *testing.T) {
	handler, _ := testHandler(t, resolverStub{})
	for _, route := range staticRoutes {
		if route.Target == "" {
			continue
		}
		t.Run(route.Path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, strings.ToUpper(route.Path), nil))
			if response.Code != route.Status || response.Header().Get("Location") != route.Target {
				t.Errorf("redirect = (%d, %q), want (%d, %q)", response.Code, response.Header().Get("Location"), route.Status, route.Target)
			}
			if !strings.HasPrefix(route.Target, "/browse?") {
				return
			}
			parsed, err := url.Parse(route.Target)
			if err != nil {
				t.Fatalf("url.Parse(%q): %v", route.Target, err)
			}
			query, err := catalog.ParseQuery(parsed.Query())
			if err != nil {
				t.Errorf("catalog.ParseQuery(%q): %v", parsed.RawQuery, err)
				return
			}
			if got := query.URL(); got != route.Target {
				t.Errorf("Query.URL() = %q, want %q", got, route.Target)
			}
		})
	}
}

func TestBlankRoutesFallThroughAndLog(t *testing.T) {
	handler, logs := testHandler(t, resolverStub{})
	for _, route := range staticRoutes {
		if route.Target != "" {
			continue
		}
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.URL.Path = route.Path
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", route.Path, response.Code)
		}
	}
	if got := strings.Count(logs.String(), `"event":"legacy_redirect"`); got != 46 {
		t.Errorf("legacy redirect log count = %d, want 46", got)
	}
}

func TestDetailsRedirects(t *testing.T) {
	for _, test := range []struct {
		name     string
		url      string
		resolver resolverStub
		status   int
		location string
	}{
		{name: "publication", url: detailsPath + "?Pub_ID=pub-1", resolver: resolverStub{item: domainlegacyredirect.ItemRef{Kind: models.CatalogItemKindPublication, ID: "pub-1"}}, status: 308, location: "/publications/pub-1"},
		{name: "form print", url: detailsPrinterPath + "?pub_id=form-1", resolver: resolverStub{item: domainlegacyredirect.ItemRef{Kind: models.CatalogItemKindForm, ID: "form-1"}}, status: 308, location: "/forms/form-1"},
		{name: "missing", url: detailsPath, resolver: resolverStub{}, status: 404},
		{name: "not found", url: detailsPath + "?PUB_ID=nope", resolver: resolverStub{err: domainlegacyredirect.ErrNotFound}, status: 404},
		{name: "failure", url: detailsPath + "?PUB_ID=pub-1", resolver: resolverStub{err: errors.New("offline")}, status: 500},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler, _ := testHandler(t, test.resolver)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.url, nil))
			if response.Code != test.status || response.Header().Get("Location") != test.location {
				t.Errorf("response = (%d, %q), want (%d, %q)", response.Code, response.Header().Get("Location"), test.status, test.location)
			}
		})
	}
}

func TestContentSearchRedirects(t *testing.T) {
	handler, _ := testHandler(t, resolverStub{})
	longQuery := strings.Repeat("x", 201)
	for _, test := range []struct {
		url      string
		status   int
		location string
	}{
		{url: contentSearchPath, status: 308, location: "/search"},
		{url: contentSearchPath + "?Q=uniform+wear", status: 308, location: "/search?q=uniform+wear"},
		{url: contentSearchPath + "?q=uniform+wear&ptype=AR", status: 307, location: "/search?q=uniform+wear"},
		{url: contentSearchPath + "?q=" + longQuery, status: 308, location: "/search?q=" + strings.Repeat("x", 200)},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.url, nil))
		if response.Code != test.status || response.Header().Get("Location") != test.location {
			t.Errorf("GET %q = (%d, %q), want (%d, %q)", test.url, response.Code, response.Header().Get("Location"), test.status, test.location)
		}
	}
}

func TestLatestPDFRedirects(t *testing.T) {
	publication := resolverStub{product: domainlegacyredirect.ProductRef{Kind: models.CatalogItemKindPublication, ItemID: "ar-1", Format: "pdf", ProductID: "product-1"}}
	form := resolverStub{product: domainlegacyredirect.ProductRef{Kind: models.CatalogItemKindForm, ItemID: "form-1", Format: "pdf", ProductID: "product-2"}}
	for _, test := range []struct {
		url      string
		resolver resolverStub
		status   int
		location string
	}{
		{url: crrdPubPath + "?PNUM=ar+1-1", resolver: publication, status: 307, location: "/publications/ar-1/download/pdf?product=product-1"},
		{url: igPubPath + "?pnum=DA+MEMO+1-1&RTYPE=PDF", resolver: form, status: 307, location: "/forms/form-1/download/pdf?product=product-2"},
		{url: crrdPubPath + "?pnum=AR%2F1", resolver: publication, status: 404},
		{url: igPubPath + "?pnum=FM+3-0&rtype=pdf", resolver: publication, status: 404},
		{url: igPubPath + "?pnum=AR+1-1&rtype=pdate", resolver: publication, status: 404},
		{url: igPubPath + "?pnum=AR+1-1", resolver: publication, status: 404},
	} {
		response := httptest.NewRecorder()
		handler, _ := testHandler(t, test.resolver)
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.url, nil))
		if response.Code != test.status || response.Header().Get("Location") != test.location {
			t.Errorf("GET %q = (%d, %q), want (%d, %q)", test.url, response.Code, response.Header().Get("Location"), test.status, test.location)
		}
	}
}

func TestLegacyProductRedirects(t *testing.T) {
	for _, test := range []struct {
		url      string
		resolver resolverStub
		status   int
		location string
	}{
		{url: "/EPUBS/DR_pubs/DR_a/file.PDF", resolver: resolverStub{product: domainlegacyredirect.ProductRef{Kind: models.CatalogItemKindPublication, ItemID: "pub-1", Format: "pdf", ProductID: "p1"}}, status: 308, location: "/publications/pub-1/download/pdf?product=p1"},
		{url: "/epubs/dr_pubs/dr_a/file.epub", resolver: resolverStub{product: domainlegacyredirect.ProductRef{Kind: models.CatalogItemKindPublication, ItemID: "pub-1", Format: "epub", ProductID: "p2"}}, status: 308, location: "/publications/pub-1/download/epub?product=p2"},
		{url: "/pub/eforms/dr_a/file.pdf", resolver: resolverStub{product: domainlegacyredirect.ProductRef{Kind: models.CatalogItemKindForm, ItemID: "form-1", Format: "pdf", ProductID: "p3"}}, status: 308, location: "/forms/form-1/download/pdf?product=p3"},
		{url: "/epubs/dr_pubs/dr_a/file.exe", resolver: resolverStub{}, status: 404},
		{url: "/epubs/dr_pubs/dr_a/missing.pdf", resolver: resolverStub{err: domainlegacyredirect.ErrNotFound}, status: 404},
	} {
		response := httptest.NewRecorder()
		handler, _ := testHandler(t, test.resolver)
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.url, nil))
		if response.Code != test.status || response.Header().Get("Location") != test.location {
			t.Errorf("GET %q = (%d, %q), want (%d, %q)", test.url, response.Code, response.Header().Get("Location"), test.status, test.location)
		}
	}
}

func TestUnknownPathFallsThroughWithoutLegacyLog(t *testing.T) {
	handler, logs := testHandler(t, resolverStub{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))
	if response.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", response.Code)
	}
	if strings.Contains(logs.String(), "legacy_redirect") {
		t.Errorf("logs contain legacy redirect event: %s", logs.String())
	}
}

func testHandler(t *testing.T, resolver resolverStub) (http.Handler, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	fallback := func(writer http.ResponseWriter, _ *http.Request) {
		http.Error(writer, "not found", http.StatusNotFound)
	}
	return New(logger, resolver, fallback), &logs
}
