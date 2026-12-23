package viewer

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func renderSidebar(t *testing.T, sections []SidebarSectionView) string {
	t.Helper()

	var rendered bytes.Buffer
	if err := Sidebar(sections).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render sidebar: %v", err)
	}

	return rendered.String()
}

func TestSidebarRendersAccessibleSectionLinks(t *testing.T) {
	body := renderSidebar(t, []SidebarSectionView{
		{
			ID: "introduction", Heading: "Introduction", IsCurrent: true, IsExpanded: true,
			Children: []SidebarSectionView{{ID: "purpose", Heading: "Purpose"}},
		},
		{ID: "operations", Heading: "Operations"},
	})

	for _, want := range []string{
		`data-publication-navigation`,
		`data-publication-menu-toggle`,
		`aria-controls="publication-sidebar"`,
		`aria-expanded="false"`,
		`id="publication-sidebar"`,
		`data-publication-sidebar`,
		`<nav aria-labelledby="publication-sections-heading">`,
		`Contents`,
		`href="#introduction"`,
		`data-sidebar-section-id="introduction" aria-current="location"`,
		`aria-controls="sidebar-children-introduction"`,
		`aria-expanded="true"`,
		`publication-section-item-expanded`,
		`href="#purpose"`,
		`publication-section-list-nested`,
		`href="#operations"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("sidebar does not contain %q", want)
		}
	}

	if strings.Index(body, "Introduction") > strings.Index(body, "Operations") {
		t.Error("sidebar does not preserve section order")
	}
}

func TestSidebarOmitsEmptyNavigation(t *testing.T) {
	if body := renderSidebar(t, nil); body != "" {
		t.Errorf("empty sidebar rendered %q", body)
	}
}

func TestSidebarEscapesSectionValues(t *testing.T) {
	body := renderSidebar(t, []SidebarSectionView{
		{ID: `bad"><script>`, Heading: `<script>alert("heading")</script>`},
	})

	for _, unsafe := range []string{
		`<script>`,
		`href="#bad"><script>`,
	} {
		if strings.Contains(body, unsafe) {
			t.Errorf("sidebar contains unescaped value %q", unsafe)
		}
	}
}
