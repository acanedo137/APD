package browse

import (
	"net/url"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

func TestNewPageViewBuildsSelectedChipsWithoutImplicitDefaults(t *testing.T) {
	query := catalog.Query{
		Text:         "readiness",
		Kinds:        []models.CatalogItemKind{models.CatalogItemKindPublication},
		Types:        []string{"ar", "pam"},
		Statuses:     []models.CatalogStatus{models.CatalogStatusActive},
		Availability: []models.CatalogAvailability{models.CatalogAvailabilityAvailable},
		Sort:         catalog.SortNumber,
		Page:         3,
	}
	view := NewPageView(query, catalog.Page{Facets: catalog.CanonicalFacets()}, "")
	if view.ActiveFilterCount != 4 {
		t.Errorf("ActiveFilterCount = %d, want search, kind, and two types", view.ActiveFilterCount)
	}
	labels := make([]string, 0, len(view.Chips))
	for _, chip := range view.Chips {
		labels = append(labels, chip.Label)
		if strings.Contains(chip.RemoveURL, "page=") {
			t.Errorf("chip %q removal URL retained page: %q", chip.Label, chip.RemoveURL)
		}
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"Search: readiness", "Catalog item type: Publications", "Type: AR", "Type: PAM"} {
		if !strings.Contains(joined, want) {
			t.Errorf("chips %v do not contain %q", labels, want)
		}
	}
}

func TestNewPageViewPreservesRepeatedSelections(t *testing.T) {
	query := catalog.Query{
		Types:        []string{"ar", "pam"},
		Statuses:     []models.CatalogStatus{models.CatalogStatusActive, models.CatalogStatusInactive},
		Availability: []models.CatalogAvailability{models.CatalogAvailabilityAvailable},
		Sort:         catalog.SortNumber,
		Page:         1,
	}
	view := NewPageView(query, catalog.Page{Facets: catalog.CanonicalFacets()}, "")
	selected := make(map[string]bool)
	for _, group := range view.Filters {
		for _, option := range group.Options {
			if option.Selected {
				selected[group.Name+":"+option.Value] = true
			}
		}
	}
	for _, group := range view.PillGroups {
		for _, pill := range group.Options {
			if pill.Selected {
				selected["type:"+strings.ToLower(strings.ReplaceAll(pill.Label, " ", "_"))] = true
			}
		}
	}
	for _, want := range []string{"type:ar", "type:pam", "status:active", "status:inactive"} {
		if !selected[want] {
			t.Errorf("selected options %v do not contain %q", selected, want)
		}
	}
}

func TestNewPageViewTreatsDefaultOnlyQueryAsImplicit(t *testing.T) {
	query, err := catalog.ParseQuery(url.Values{"status": {"active"}})
	if err != nil {
		t.Fatalf("ParseQuery() error = %v", err)
	}
	view := NewPageView(query, catalog.Page{Facets: catalog.CanonicalFacets()}, "")
	if view.ActiveFilterCount != 0 || len(view.Chips) != 0 {
		t.Errorf("default-only chips = %+v, want no active chips", view.Chips)
	}
}

func TestResultActionsHideRestrictedAndUnavailableDestinations(t *testing.T) {
	restricted := models.CatalogItem{Access: models.CatalogAccessRestricted, Products: []models.Product{{URL: "https://restricted.example", Available: true}}}
	if actions := resultActions(restricted); len(actions) != 0 {
		t.Errorf("restricted actions = %v, want none", actions)
	}
	public := models.CatalogItem{Access: models.CatalogAccessPublic, Products: []models.Product{
		{Label: "Unavailable", URL: "https://example.mil/missing", Available: false},
		{Label: "CAC", URL: "https://example.mil/cac", Available: true, CACRestricted: true},
		{Label: "PDF", URL: "https://example.mil/public", Available: true, External: true},
		{Label: "Download EPUB", URL: "https://example.mil/book.epub", Available: true},
	}}
	actions := resultActions(public)
	if len(actions) != 1 || actions[0].Label != "Open PDF" || !actions[0].External {
		t.Errorf("public actions = %+v, want only external Open PDF", actions)
	}
}

func TestViewerPathUsesEligiblePublicationPDF(t *testing.T) {
	eligiblePDF := models.Product{ID: "pdf", Format: "PDF", BlobKey: "publications/ar-1.pdf", Available: true}
	tests := []struct {
		name string
		item models.CatalogItem
		want string
	}{
		{name: "publication PDF", item: models.CatalogItem{ID: "ar-1", Kind: models.CatalogItemKindPublication, Access: models.CatalogAccessPublic, Products: []models.Product{eligiblePDF}}, want: "/publications/ar-1/viewer/pdf"},
		{name: "publication PDF form variant", item: models.CatalogItem{ID: "ar-2", Kind: models.CatalogItemKindPublication, Access: models.CatalogAccessPublic, Products: []models.Product{{ID: "pdf-f", Format: "PDF-F", BlobKey: "publications/ar-2.pdf", Available: true}}}, want: "/publications/ar-2/viewer/pdf"},
		{name: "form", item: models.CatalogItem{ID: "da-form-1", Kind: models.CatalogItemKindForm, Access: models.CatalogAccessPublic, Products: []models.Product{eligiblePDF}}},
		{name: "external PDF", item: models.CatalogItem{ID: "ar-3", Kind: models.CatalogItemKindPublication, Access: models.CatalogAccessPublic, Products: []models.Product{{ID: "pdf", Format: "PDF", URL: "https://example.mil/ar-3.pdf", Available: true, External: true}}}},
		{name: "restricted publication", item: models.CatalogItem{ID: "ar-4", Kind: models.CatalogItemKindPublication, Access: models.CatalogAccessRestricted, Products: []models.Product{eligiblePDF}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := viewerPath(test.item); got != test.want {
				t.Errorf("viewerPath() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNewPageViewChipsForAllStatusAndAvailability(t *testing.T) {
	query, err := catalog.ParseQuery(url.Values{
		"status":       {catalog.FilterAll},
		"availability": {catalog.FilterAll},
	})
	if err != nil {
		t.Fatalf("ParseQuery() error = %v", err)
	}
	view := NewPageView(query, catalog.Page{Facets: catalog.CanonicalFacets()}, "")
	if view.ActiveFilterCount != 2 {
		t.Fatalf("ActiveFilterCount = %d, want 2", view.ActiveFilterCount)
	}
	labels := make([]string, 0, len(view.Chips))
	for _, chip := range view.Chips {
		labels = append(labels, chip.Label)
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"Status: All statuses", "Availability: All availability"} {
		if !strings.Contains(joined, want) {
			t.Errorf("chips %v do not contain %q", labels, want)
		}
	}
}

func TestNewPageViewCarriesReturnURLOnDialogPath(t *testing.T) {
	query, err := catalog.ParseQuery(url.Values{"type": {"ar"}})
	if err != nil {
		t.Fatalf("ParseQuery() error = %v", err)
	}
	view := NewPageView(query, catalog.Page{
		Items: []models.CatalogItem{{ID: "ar-1", Kind: models.CatalogItemKindPublication, Number: "AR 1-1", Type: "ar"}},
	}, "")
	if len(view.Results.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(view.Results.Items))
	}
	want := "/browse/publication/ar-1/detail?return=%2Fbrowse%3Ftype%3Dar"
	if got := view.Results.Items[0].DialogPath; got != want {
		t.Errorf("DialogPath = %q, want %q", got, want)
	}
}

func TestPillLinksReplaceTypeSelection(t *testing.T) {
	query := catalog.Query{
		Types:        []string{"ar", "pam"},
		Statuses:     []models.CatalogStatus{models.CatalogStatusActive},
		Availability: []models.CatalogAvailability{models.CatalogAvailabilityAvailable},
		Sort:         catalog.SortNumber,
		Page:         1,
	}
	groups := pillGroups(query, catalog.CanonicalFacets().Types)
	for _, group := range groups {
		for _, pill := range group.Options {
			if pill.Label == "FM" {
				if pill.URL != "/browse?type=fm" {
					t.Errorf("FM pill URL = %q, want single canonical type", pill.URL)
				}
				return
			}
		}
	}
	t.Fatal("FM pill not found")
}

func TestPillGroupsPutFormsFirstAndExpandTypeNames(t *testing.T) {
	groups := pillGroups(catalog.Query{Sort: catalog.SortNumber, Page: 1}, catalog.CanonicalFacets().Types)
	if len(groups) == 0 || groups[0].Label != "Forms" {
		t.Fatalf("first pill group = %q, want Forms", groups[0].Label)
	}
	for _, group := range groups {
		for _, pill := range group.Options {
			if pill.Label == "TC" {
				if pill.Title != "Training Circulars" {
					t.Errorf("TC title = %q, want Training Circulars", pill.Title)
				}
				return
			}
		}
	}
	t.Fatal("TC pill not found")
}
