package viewer

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

func renderContentNode(t *testing.T, node ContentNodeView) string {
	t.Helper()
	var rendered bytes.Buffer
	if err := ContentNode(node).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render content node: %v", err)
	}
	return rendered.String()
}

func TestContentNodeDispatchesUsedKinds(t *testing.T) {
	tests := []struct {
		kind      models.NodeKind
		wantClass string
	}{
		{models.NodeKindCover, "publication-cover"},
		{models.NodeKindSummaryOfChange, "publication-summary-of-change"},
		{models.NodeKindTableOfContents, "publication-table-of-contents"},
		{models.NodeKindChapter, "publication-chapter"},
		{models.NodeKindSection, "publication-section"},
		{models.NodeKindParagraph, "publication-paragraph"},
		{models.NodeKindSubparagraph, "publication-subparagraph"},
		{models.NodeKindList, "publication-content-list"},
		{models.NodeKindListItem, "publication-list-item"},
		{models.NodeKindNote, "publication-note"},
		{models.NodeKindFigure, "publication-figure"},
		{models.NodeKindRearMatter, "publication-rear-matter"},
		{models.NodeKindAppendix, "publication-appendix"},
		{models.NodeKindReferenceSection, "publication-reference-section"},
		{models.NodeKindReferenceEntry, "publication-reference-entry"},
		{models.NodeKindGlossary, "publication-glossary"},
		{models.NodeKindGlossaryEntry, "publication-glossary-entry"},
		{models.NodeKindIndex, "publication-index"},
		{models.NodeKindIndexEntry, "publication-index-entry"},
		{models.NodeKindAuthentication, "publication-authentication"},
		{models.NodeKindTable, "publication-table"},
		{models.NodeKindTableRow, "publication-table-row"},
		{models.NodeKindTableCell, "publication-table-cell"},
	}

	for _, test := range tests {
		t.Run(string(test.kind), func(t *testing.T) {
			body := renderContentNode(t, ContentNodeView{
				ID:           "node",
				Kind:         test.kind,
				Title:        "Heading",
				Content:      "Content",
				Path:         "/publications/example/node",
				HeadingLevel: 2,
				RowSpan:      1,
				ColumnSpan:   1,
			})
			if !strings.Contains(body, test.wantClass) {
				t.Errorf("rendered node does not contain class %q: %s", test.wantClass, body)
			}
		})
	}
}

func TestLogicalContainersRenderOnlyTheirChildren(t *testing.T) {
	for _, kind := range []models.NodeKind{
		models.NodeKindFrontMatter,
		models.NodeKindBody,
	} {
		body := renderContentNode(t, ContentNodeView{
			ID:      string(kind),
			Kind:    kind,
			Title:   "Internal container",
			Content: "Internal container text",
			Children: []ContentNodeView{{
				ID:      "child",
				Kind:    models.NodeKindParagraph,
				Label:   "1-1",
				Content: "Visible child text.",
			}},
		})

		if strings.Contains(body, "Internal container") {
			t.Errorf("%s renderer exposes its logical container: %s", kind, body)
		}
		if !strings.Contains(body, "Visible child text.") {
			t.Errorf("%s renderer omits its children: %s", kind, body)
		}
	}
}

func TestStructuralNodeDoesNotRepeatCaseVariantOfItsHeading(t *testing.T) {
	body := renderContentNode(t, ContentNodeView{
		ID:           "army-operations",
		Kind:         models.NodeKindSection,
		Title:        "Army Operations",
		Content:      "ARMY OPERATIONS",
		HeadingLevel: 4,
	})

	if strings.Count(strings.ToLower(body), "army operations") != 1 {
		t.Errorf("section repeats its heading as body text: %s", body)
	}
}

func TestParagraphNodeRendersItsIdentifierAndSemanticList(t *testing.T) {
	body := renderContentNode(t, ContentNodeView{
		ID:      "para-1-2",
		Kind:    models.NodeKindParagraph,
		Label:   "1-2",
		Title:   "Capabilities",
		Content: "1-2. Capabilities include—",
		Children: []ContentNodeView{{
			ID:   "para-1-2-list",
			Kind: models.NodeKindList,
			Children: []ContentNodeView{{
				ID:      "para-1-2-list-item-1",
				Kind:    models.NodeKindListItem,
				Content: "First capability.",
			}},
		}},
	})

	for _, want := range []string{
		`<h6>1-2. Capabilities`,
		`<p>Capabilities include—</p>`,
		`<ul id="para-1-2-list"`,
		`<li id="para-1-2-list-item-1"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("paragraph does not contain %q: %s", want, body)
		}
	}
	if strings.Contains(body, "<p>1-2.") {
		t.Errorf("paragraph number remains in body text: %s", body)
	}
}

func TestListNodeRendersNestedSourceLabels(t *testing.T) {
	body := renderContentNode(t, ContentNodeView{
		ID:   "para-3-2-subparagraphs",
		Kind: models.NodeKindList,
		Children: []ContentNodeView{{
			ID:      "para-3-2-a",
			Kind:    models.NodeKindListItem,
			Label:   "a.",
			Content: "Hair standards.",
			Children: []ContentNodeView{{
				ID:   "para-3-2-a-subparagraphs",
				Kind: models.NodeKindList,
				Children: []ContentNodeView{{
					ID:      "para-3-2-a-1",
					Kind:    models.NodeKindListItem,
					Label:   "(1)",
					Content: "Male haircuts.",
				}},
			}},
		}},
	})

	for _, want := range []string{
		`<ol id="para-3-2-subparagraphs"`,
		`<span class="publication-list-marker">a.</span>`,
		`<ol id="para-3-2-a-subparagraphs"`,
		`<span class="publication-list-marker">(1)</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("nested list does not contain %q: %s", want, body)
		}
	}
}

func TestFigureNodeRendersItsImageAndCaption(t *testing.T) {
	body := renderContentNode(t, ContentNodeView{
		ID:          "figure-3-1",
		Kind:        models.NodeKindFigure,
		Label:       "3-1",
		Title:       "Male grooming standards",
		Path:        "/publications/ar-670-1/figure-3-1",
		AssetURL:    "/static/images/publications/ar-670-1/figure-3-1.png",
		AssetAlt:    "Diagram showing male grooming measurements",
		ImageWidth:  620,
		ImageHeight: 330,
	})

	for _, want := range []string{
		`<figure id="figure-3-1"`,
		`src="/static/images/publications/ar-670-1/figure-3-1.png"`,
		`alt="Diagram showing male grooming measurements"`,
		`width="620" height="330"`,
		`Figure 3-1. Male grooming standards`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("figure does not contain %q: %s", want, body)
		}
	}
}

func TestTableNodeRendersSemanticHierarchy(t *testing.T) {
	body := renderContentNode(t, ContentNodeView{
		ID:           "table-b-2",
		Kind:         models.NodeKindTable,
		Title:        "Army command relationships",
		Path:         "/publications/fm-3-0/table-b-2",
		HeadingLevel: 3,
		Children: []ContentNodeView{{
			ID:   "table-b-2-row-1",
			Kind: models.NodeKindTableRow,
			Children: []ContentNodeView{{
				ID:              "table-b-2-row-1-cell-1",
				Kind:            models.NodeKindTableCell,
				Content:         "Relationship",
				TableCellHeader: true,
				RowSpan:         1,
				ColumnSpan:      2,
			}},
		}},
	})

	for _, want := range []string{
		`<figure id="table-b-2"`,
		`<figcaption>Army command relationships`,
		`<table><tbody><tr id="table-b-2-row-1"`,
		`<th id="table-b-2-row-1-cell-1"`,
		`scope="col" rowspan="1" colspan="2"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered table does not contain %q: %s", want, body)
		}
	}
}

func TestContentNodeEscapesSpecializedValues(t *testing.T) {
	body := renderContentNode(t, ContentNodeView{
		ID:           "term",
		Kind:         models.NodeKindGlossaryEntry,
		GlossaryTerm: `<script>alert("term")</script>`,
		Content:      `<img src=x onerror=alert("content")>`,
		Path:         "/publications/example/term",
		HeadingLevel: 3,
	})
	if strings.Contains(body, "<script>") || strings.Contains(body, "<img") {
		t.Errorf("specialized renderer emitted unescaped content: %s", body)
	}
}
