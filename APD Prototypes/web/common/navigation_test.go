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

func TestPrimaryNavigationOmitsCatalogMenusWhenDisabled(t *testing.T) {
	for _, item := range PrimaryNavigation(false) {
		if item.Label == "Forms" || item.Label == "Publications" {
			t.Errorf("PrimaryNavigation(false) included %q", item.Label)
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
