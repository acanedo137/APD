package common

import (
	"net/url"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
)

func TestPrimaryNavigationLinksAreValid(t *testing.T) {
	items := PrimaryNavigation(true)
	if len(items) == 0 {
		t.Fatal("PrimaryNavigation() returned no items")
	}
	for _, item := range items {
		validateNavigationItem(t, item)
	}
}

func TestPrimaryNavigationAlwaysIncludesAllSections(t *testing.T) {
	want := []string{"Forms", "Publications", "Strategic Documents", "Resources", "Browse"}
	for _, enabled := range []bool{false, true} {
		items := PrimaryNavigation(enabled)
		if len(items) != len(want) {
			t.Fatalf("PrimaryNavigation(%t) returned %d items, want %d", enabled, len(items), len(want))
		}
		for index, label := range want {
			if items[index].Label != label {
				t.Errorf("PrimaryNavigation(%t)[%d].Label = %q, want %q", enabled, index, items[index].Label, label)
			}
		}
	}
}

func validateNavigationItem(t *testing.T, item NavigationItem) {
	t.Helper()
	if item.Label == "" {
		t.Errorf("navigation item has empty label: %+v", item)
	}
	validateNavigationPath(t, item)
	for _, child := range item.Children {
		validateNavigationItem(t, child)
	}
	for _, group := range item.Groups {
		if group.Label == "" {
			t.Errorf("navigation item %q has group with empty label", item.Label)
		}
		for _, groupItem := range group.Items {
			validateNavigationItem(t, groupItem)
		}
	}
}

func validateNavigationPath(t *testing.T, item NavigationItem) {
	t.Helper()
	if item.Heading {
		if item.Path != "" {
			t.Errorf("heading %q has non-empty path %q", item.Label, item.Path)
		}
		return
	}
	if item.Path == "" {
		t.Errorf("navigation item %q has empty path", item.Label)
		return
	}
	parsed, err := url.Parse(item.Path)
	if err != nil {
		t.Errorf("navigation item %q has invalid URL %q: %v", item.Label, item.Path, err)
		return
	}
	if parsed.Path != "/browse" {
		return
	}
	if _, err := catalog.ParseQuery(parsed.Query()); err != nil {
		t.Errorf("navigation item %q has invalid Browse query %q: %v", item.Label, item.Path, err)
	}
}
