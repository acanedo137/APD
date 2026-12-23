package resources

import (
	"context"
	"encoding/xml"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	domain "code.cdso.army.mil/ai2c/armypubs/app/internal/resources"
)

type serviceStub struct {
	pages    []models.ResourcePage
	releases []models.Release
	abca     domain.ABCAPage
	export   []models.ABCAEntry
	err      error
}

func (s serviceStub) ListResourcePages(context.Context) ([]models.ResourcePage, error) {
	return s.pages, s.err
}
func (s serviceStub) GetResourcePage(_ context.Context, slug string) (models.ResourcePage, error) {
	if s.err != nil {
		return models.ResourcePage{}, s.err
	}
	for _, page := range s.pages {
		if page.Slug == slug {
			return page, nil
		}
	}
	return models.ResourcePage{}, domain.ErrNotFound
}
func (s serviceStub) ListReleases(context.Context) ([]models.Release, error) {
	return s.releases, s.err
}
func (s serviceStub) GetRelease(context.Context, string) (models.Release, error) {
	if s.err != nil {
		return models.Release{}, s.err
	}
	return s.releases[0], nil
}
func (s serviceStub) ListABCA(context.Context) ([]models.ABCAEntry, error) {
	if s.err != nil {
		return nil, s.err
	}
	if len(s.abca.Items) > 0 {
		return s.abca.Items, nil
	}
	return s.export, nil
}
func handlerFor(s domain.Repository) http.Handler {
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), domain.NewService(s))
	return mux
}
func TestResourceReleaseAndABCAHTMLRoutes(t *testing.T) {
	s := serviceStub{pages: []models.ResourcePage{{Slug: "faq", Title: "Frequently Asked Questions", Sections: []models.ResourceSection{{Heading: "Finding publications"}}}}, releases: []models.Release{{ID: "2026-10-23", Title: "Publishing actions", Date: "2026-10-23", Actions: []models.ReleaseAction{{Group: "Administrative", Number: "AR 1-1", Title: "Planning", Action: "Revised"}}}}, abca: domain.ABCAPage{Items: []models.ABCAEntry{{Term: "APD", Description: "Army Publishing Directorate"}}, TotalItems: 1, TotalPages: 1}}
	for _, test := range []struct{ path, want string }{{"/resources", "Resources"}, {"/resources/faq", "Frequently Asked Questions"}, {"/resources/releases", "Current weekly actions"}, {"/resources/releases/2026-10-23", "Administrative"}, {"/resources/abca?term=APD", "Army Publishing Directorate"}} {
		r := httptest.NewRecorder()
		handlerFor(s).ServeHTTP(r, httptest.NewRequest(http.MethodGet, test.path, nil))
		if r.Code != 200 || !strings.Contains(r.Body.String(), test.want) {
			t.Errorf("%s=%d %q", test.path, r.Code, r.Body.String())
		}
	}
}
func TestReleaseFeedAndABCAExport(t *testing.T) {
	s := serviceStub{releases: []models.Release{{ID: "2026-10-23", Title: "Publishing actions", Date: "2026-10-23", Actions: []models.ReleaseAction{{Number: "AR 1-1"}}}}, export: []models.ABCAEntry{{Term: "APD", Description: "Army Publishing Directorate"}}}
	for _, test := range []struct{ path, content, want string }{{"/resources/releases/feed.xml", "application/rss+xml", "<rss version=\"2.0\">"}, {"/resources/abca.csv?term=APD", "text/csv", "APD,Army Publishing Directorate"}} {
		r := httptest.NewRecorder()
		handlerFor(s).ServeHTTP(r, httptest.NewRequest(http.MethodGet, test.path, nil))
		if r.Code != 200 || !strings.Contains(r.Header().Get("Content-Type"), test.content) || !strings.Contains(r.Body.String(), test.want) {
			t.Errorf("%s=%d %s %q", test.path, r.Code, r.Header().Get("Content-Type"), r.Body.String())
		}
	}
}

func TestReleaseHTMLAndFeedUseSameIssues(t *testing.T) {
	const title = `Publishing actions <October 23> & "updates"`
	service := serviceStub{releases: []models.Release{{ID: "2026-10-23", Title: title, Date: "2026-10-23", Actions: []models.ReleaseAction{{Group: "Administrative", Number: "AR 1-1"}}}}}
	handler := handlerFor(service)
	for _, path := range []string{"/resources/releases", "/resources/releases/feed.xml"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Errorf("%s response = %d %q", path, response.Code, response.Body.String())
		}
		if path == "/resources/releases" && !strings.Contains(response.Body.String(), "Publishing actions &lt;October 23&gt; &amp; &#34;updates&#34;") {
			t.Errorf("%s response did not escape title: %q", path, response.Body.String())
		}
		if path == "/resources/releases/feed.xml" {
			if !strings.Contains(response.Body.String(), "Publishing actions &lt;October 23&gt; &amp; &#34;updates&#34;") {
				t.Errorf("%s response did not escape title: %q", path, response.Body.String())
			}
			var got rss
			if err := xml.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatalf("xml.Unmarshal(feed) error = %v", err)
			}
			if got.Channel.Items[0].Title != title {
				t.Errorf("feed title = %q, want %q", got.Channel.Items[0].Title, title)
			}
		}
	}
}

func TestABCAHTMLAndCSVUseSameFilteredResults(t *testing.T) {
	service := serviceStub{
		abca:   domain.ABCAPage{Items: []models.ABCAEntry{{Term: "APD", Description: "Army Publishing Directorate"}}, TotalItems: 1, TotalPages: 1},
		export: []models.ABCAEntry{{Term: "APD", Description: "Army Publishing Directorate"}},
	}
	handler := handlerFor(service)
	for _, path := range []string{"/resources/abca?term=APD&sort=term", "/resources/abca.csv?term=APD&sort=term"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "APD") || !strings.Contains(response.Body.String(), "Army Publishing Directorate") {
			t.Errorf("%s response = %d %q", path, response.Code, response.Body.String())
		}
	}
}

func TestResourceRoutesHandleInvalidAndMissingValues(t *testing.T) {
	response := httptest.NewRecorder()
	handlerFor(serviceStub{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/resources/abca?page=zero", nil))
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "Check the search") {
		t.Errorf("invalid ABCA response = %d %q", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	handlerFor(serviceStub{err: domain.ErrNotFound}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/resources/missing", nil))
	if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "Resource not found") {
		t.Errorf("missing resource response = %d %q", response.Code, response.Body.String())
	}
}

func TestEveryResourcePageFixtureIsReachable(t *testing.T) {
	pages := []models.ResourcePage{
		{Slug: "faq", Title: "Frequently Asked Questions", Sections: []models.ResourceSection{{Heading: "Help"}}},
		{Slug: "privacy_program", Title: "Privacy Program Principles", Sections: []models.ResourceSection{{Heading: "Principles"}}},
		{Slug: "releases/rss_help", Title: "RSS Setup Instructions", Sections: []models.ResourceSection{{Heading: "Feed"}}},
	}
	handler := handlerFor(serviceStub{pages: pages})
	for _, test := range []struct{ path, title string }{{"/resources/faq", "Frequently Asked Questions"}, {"/resources/privacy_program", "Privacy Program Principles"}, {"/resources/releases/rss_help", "RSS Setup Instructions"}} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), test.title) {
			t.Errorf("%s response = %d %q", test.path, response.Code, response.Body.String())
		}
	}
}

func TestHardCodedResourcePagesPreserveLegacyContent(t *testing.T) {
	pages := []models.ResourcePage{
		{Slug: "faq", Title: "Frequently Asked Questions"},
		{Slug: "publishing", Title: "Publishing Resources"},
		{Slug: "forms_management", Title: "Forms Management Mission and Services"},
		{Slug: "printing", Title: "Printing Management Services"},
		{Slug: "accessibility", Title: "Accessibility Statement"},
		{Slug: "privacy", Title: "Privacy Notice"},
		{Slug: "privacy_program", Title: "Privacy Program Principles"},
		{Slug: "external_link_disclaimer", Title: "External Link Disclaimer"},
		{Slug: "news", Title: "Latest News Update"},
		{Slug: "covid_19", Title: "COVID-19 Information"},
		{Slug: "releases/rss_help", Title: "RSS Setup Instructions"},
	}
	handler := handlerFor(serviceStub{pages: pages})
	tests := []struct {
		path string
		want []string
	}{
		{path: "/resources/faq", want: []string{"HQDA EXORDS", "submission requirements", "What is MY FAVORITES?", "Full-text document search is not available"}},
		{path: "/resources/publishing", want: []string{"How to Publish", "publishing-basics-publications.jpg", "Publishing Guidelines", "Publications 101 Course Schedule 2026", "Sample Memos", "SAMPLE_PC_Appt_Memo.docx", "Transfer_Proponency_Memo.pdf", "DA Letterhead"}},
		{path: "/resources/forms_management", want: []string{"Attention: Forms Management Officers", "dd0067_modified_for_DA.pdf", "APD_508_Checklist.pdf", "Sample_SSN_Elimination_Memo.pdf", "FMO Training Course Schedule", "OMB Control Number"}},
		{path: "/resources/printing", want: []string{"Media Distribution Division", "GPO MIPR Information", "UNICOR MIPR Information", "DD Form 2542"}},
		{path: "/resources/accessibility", want: []string{"Assistance and Reporting Accessibility Issues", "About Section 508", "Commitment to Accessibility"}},
		{path: "/resources/privacy", want: []string{"Information collected by this application", "uses Google Tag Manager", "Non-production deployments do not enable browser analytics", "Security monitoring"}},
		{path: "/resources/privacy_program", want: []string{"fundamental right", "Congress regulates"}},
		{path: "/resources/external_link_disclaimer", want: []string{"does not constitute endorsement", "mission of this website"}},
		{path: "/resources/news", want: []string{"March 31, 2022", "July 28, 2021", "June 21, 2021", "Army Publishing Directorate Website Enhancements", "Prioritizing Efforts-Readiness and Lethality", "apd-website-enhancement.pdf"}},
		{path: "/resources/covid_19", want: []string{"Archived information", "World Health Organization", "publication catalog"}},
		{path: "/resources/releases/rss_help", want: []string{"Add an RSS feed to Outlook", "Remove an RSS feed from Outlook", "outlook-rss-add.jpg", "outlook-rss-remove.jpg"}},
	}
	for _, test := range tests {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", test.path, response.Code, http.StatusOK)
		}
		for _, want := range test.want {
			if !strings.Contains(response.Body.String(), want) {
				t.Errorf("%s response missing %q", test.path, want)
			}
		}
	}
}
