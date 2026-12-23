package common

import (
	"bytes"
	"context"
	"html"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
	"github.com/a-h/templ"
)

func TestPageHTMX(t *testing.T) {
	for _, test := range []struct {
		name   string
		enable bool
		config string
	}{
		{name: "disabled"},
		{name: "defaults", enable: true},
		{name: "override", enable: true, config: `{"allowEval":false,"includeIndicatorStyles":false}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			options := PageOptions{EnableHTMX: test.enable, HTMXConfig: test.config, Scripts: []string{"/static/js/feature.js"}}
			if err := Page(options, templ.NopComponent).Render(context.Background(), &output); err != nil {
				t.Fatal(err)
			}
			body := html.UnescapeString(output.String())
			config := test.config
			if config == "" {
				config = DefaultHTMXConfig
			}
			meta := strings.Index(body, `name="htmx-config" content="`+config+`"`)
			htmx := strings.Index(body, `src="/static/vendor/htmx.min.js?v=2.0.11" defer`)
			feature := strings.Index(body, `src="/static/js/feature.js" defer`)
			if test.enable && !(meta >= 0 && meta < htmx && htmx < feature) {
				t.Errorf("expected HTMX config, deferred HTMX, then deferred feature script; positions = %d, %d, %d", meta, htmx, feature)
			}
			if !test.enable && (strings.Contains(body, `name="htmx-config"`) || htmx >= 0) {
				t.Error("HTMX configuration or script emitted without opt-in")
			}
		})
	}
	for _, want := range []string{`"allowEval": false`, `"includeIndicatorStyles": false`, `"code": "[45]..", "swap": true, "error": true`} {
		if !strings.Contains(DefaultHTMXConfig, want) {
			t.Errorf("default HTMX config lacks %s", want)
		}
	}
}

func TestPageGoogleTagManager(t *testing.T) {
	tests := []struct {
		name        string
		containerID string
		wantScript  bool
	}{
		{name: "disabled"},
		{name: "enabled", containerID: "GTM-TEST1234", wantScript: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			if test.containerID != "" {
				ctx = requestcontext.WithGTMContainerID(ctx, test.containerID)
			}
			var output bytes.Buffer
			if err := Page(PageOptions{Title: "Test"}, templ.NopComponent).Render(ctx, &output); err != nil {
				t.Fatalf("Page().Render() returned an error: %v", err)
			}
			body := output.String()
			hasScript := strings.Contains(body, "/static/js/google-tag-manager.js")
			if hasScript != test.wantScript {
				t.Errorf("GTM script present = %t, want %t", hasScript, test.wantScript)
			}
			if test.wantScript && !strings.Contains(body, `data-container-id="GTM-TEST1234"`) {
				t.Errorf("page does not contain configured GTM container ID: %s", body)
			}
			if test.wantScript && !strings.Contains(body, " async") {
				t.Errorf("GTM script is not loaded asynchronously: %s", body)
			}
		})
	}
}

func TestPageUsesStandardTemplateShell(t *testing.T) {
	var output bytes.Buffer
	if err := Page(PageOptions{Title: "Test"}, templ.NopComponent).Render(context.Background(), &output); err != nil {
		t.Fatalf("Page().Render() returned an error: %v", err)
	}
	body := output.String()
	for _, want := range []string{
		`class="apd-gov-banner"`,
		`class="apd-topbar"`,
		`class="apd-brand"`,
		`aria-label="Home"`,
		`id="compact-search-slot"`,
		`data-always-docked="true"`,
		`id="apd-search-module"`,
		`data-category-trigger`,
		`data-category="Strategic Documents"`,
		`class="hp1-footer"`,
		`class="footer-main"`,
		`id="fb-dock"`,
		`src="/static/js/standard-template.js"`,
		`src="/static/js/home-search.js"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("shared page shell does not contain %q", want)
		}
	}
	if strings.Contains(body, `id="main-search-slot"`) {
		t.Error("standard page shell should render the compacted search bar in the header, not an on-page main-search-slot")
	}
}

func TestPageAlwaysRendersCompletePrimaryNavigation(t *testing.T) {
	ctx := requestcontext.WithCatalogNavigation(context.Background(), false)
	var output bytes.Buffer
	if err := Page(PageOptions{Title: "Test"}, templ.NopComponent).Render(ctx, &output); err != nil {
		t.Fatalf("Page().Render() returned an error: %v", err)
	}
	body := html.UnescapeString(output.String())
	for _, label := range []string{"Forms", "Publications", "Strategic Documents", "Resources", "Browse"} {
		if !strings.Contains(body, ">"+label+"<") {
			t.Errorf("shared header does not render %q when catalog navigation is disabled", label)
		}
	}
}

func TestPageCanHideStandardSearch(t *testing.T) {
	var output bytes.Buffer
	if err := Page(PageOptions{Title: "Home", HideStandardSearch: true}, templ.NopComponent).Render(context.Background(), &output); err != nil {
		t.Fatalf("Page().Render() returned an error: %v", err)
	}
	body := output.String()
	if strings.Contains(body, `id="main-search-slot"`) || strings.Contains(body, `id="apd-search-module"`) || strings.Contains(body, `data-always-docked="true"`) {
		t.Error("page rendered the standard compact search despite HideStandardSearch")
	}
	if !strings.Contains(body, `id="compact-search-slot"`) {
		t.Error("shared header does not contain the compact docking slot")
	}
}

func TestPageFavicon(t *testing.T) {
	var output bytes.Buffer
	if err := Page(PageOptions{Title: "Test"}, templ.NopComponent).Render(context.Background(), &output); err != nil {
		t.Fatalf("Page().Render() returned an error: %v", err)
	}
	if !strings.Contains(output.String(), `<link rel="icon" type="image/png" href="/static/images/brand/favicon.png">`) {
		t.Errorf("page does not contain the Army favicon link: %s", output.String())
	}
}