package viewer

import (
	"encoding/json"
	"testing"
	"time"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

func TestNewPageViewMapsDocumentAndCurrentNode(t *testing.T) {
	document := modelDocument()
	view := mustNewPageView(t, document, "operations")

	if view.PageTitle != "FM 3-0 — Operations" {
		t.Errorf("PageTitle = %q", view.PageTitle)
	}
	if len(view.Publication.Products) != 1 || view.Publication.Products[0].URL != "https://example.test/download" {
		t.Errorf("Products = %#v, want canonical download", view.Publication.Products)
	}
	if len(view.Nodes) != 2 {
		t.Fatalf("node count = %d, want 2", len(view.Nodes))
	}
	if view.Nodes[0].Path != "/publications/fm-3-0/viewer/introduction" {
		t.Errorf("first node path = %q", view.Nodes[0].Path)
	}
	if view.Nodes[0].IsCurrent {
		t.Error("first node unexpectedly marked current")
	}
	if !view.Nodes[1].IsCurrent {
		t.Error("selected node is not marked current")
	}
}

func TestNewPageViewMapsPublicationMetadataHistoryAndRelationships(t *testing.T) {
	document := modelDocument()
	effectiveDate := time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC)
	expirationDate := time.Date(2030, time.April, 1, 0, 0, 0, 0, time.UTC)
	document.Version.IssueDate = time.Date(2025, time.March, 21, 0, 0, 0, 0, time.UTC)
	document.Version.EffectiveDate = &effectiveDate
	document.Version.ExpirationDate = &expirationDate
	document.Version.LifecycleStatus = models.LifecycleCurrent
	document.Publication.IssueDate = document.Version.IssueDate
	document.Publication.EffectiveDate = &effectiveDate
	document.Publication.ExpirationDate = &expirationDate
	document.Publication.LifecycleStatus = models.LifecycleCurrent
	document.Publication.IDN = "123456"
	document.Publication.PIN = "654321"
	document.Publication.Proponent = "T2COM"
	document.Publication.IssuingHeadquarters = "Headquarters, Department of the Army"
	document.Publication.UnitOfIssue = "PDF"
	document.Publication.DistributionStatement = "Approved for public release."
	document.RevisionEvents = []models.RevisionEvent{{RevisionDate: effectiveDate, RevisionKind: "Revision"}}
	document.Relationships = []models.Relationship{{Kind: models.RelationshipKindSupersedes, TargetPublicationID: "fm-2-0", TargetVersionID: "opaque-version-id", DisplayText: "FM 2-0"}}

	view := mustNewPageView(t, document, "")
	publication := view.Publication
	if publication.Status != "Active" || publication.IssueDate != "2025-03-21" || publication.EffectiveDate != "2025-04-01" || publication.ExpirationDate != "2030-04-01" {
		t.Errorf("publication dates/status = %#v", publication)
	}
	if publication.IDN != "123456" || publication.PIN != "654321" || publication.Proponent != "T2COM" || publication.UnitOfIssue != "PDF" {
		t.Errorf("publication metadata = %#v", publication)
	}
	if len(publication.Revisions) != 1 || publication.Revisions[0].Kind != "Revision" {
		t.Errorf("revisions = %#v", publication.Revisions)
	}
	if len(publication.Relationships) != 1 || publication.Relationships[0].URL != "/publications/fm-2-0" {
		t.Errorf("relationships = %#v", publication.Relationships)
	}
}

func TestNewPageViewMarksMissingProductUnavailable(t *testing.T) {
	document := modelDocument()
	document.Publication.Products = nil
	document.Publication.UnitOfIssue = "PDF"

	view := mustNewPageView(t, document, "")
	if len(view.Publication.Products) != 1 || view.Publication.Products[0].Available || view.Publication.Products[0].Label != "Product unavailable" {
		t.Errorf("products = %#v, want explicit unavailable product", view.Publication.Products)
	}
}

func TestNewPageViewMapsExternalRestrictedProducts(t *testing.T) {
	document := modelDocument()
	document.Publication.Products[0].External = true
	document.Publication.Products[0].CACRestricted = true

	view := mustNewPageView(t, document, "")
	if len(view.Publication.Products) != 1 || !view.Publication.Products[0].External || !view.Publication.Products[0].CACRestricted {
		t.Errorf("products = %#v, want external CAC-restricted product", view.Publication.Products)
	}
}

func TestNewPageViewBuildsSectionSidebar(t *testing.T) {
	document := modelDocument()
	document.ContentNodes[1].ParentID = document.ContentNodes[0].ID
	document.ContentNodes[1].Sequence = 1
	document.ContentNodes = append(document.ContentNodes,
		models.ContentNode{
			ID:             "fm-3-0@2025-03-21/execution",
			LogicalID:      "execution",
			Kind:           models.NodeKindSection,
			Sequence:       2,
			Title:          "Execution",
			SourceText:     "Execution text.",
			NormalizedText: "Execution text.",
		},
		models.ContentNode{
			ID:             "fm-3-0@2025-03-21/tempo",
			ParentID:       "fm-3-0@2025-03-21/execution",
			LogicalID:      "tempo",
			Kind:           models.NodeKindParagraph,
			Sequence:       1,
			Title:          "Tempo",
			SourceText:     "Tempo text.",
			NormalizedText: "Tempo text.",
		},
	)

	tests := []struct {
		name           string
		currentNodeID  models.LogicalNodeID
		currentSection string
	}{
		{name: "publication route selects first section", currentSection: "introduction"},
		{name: "selected section", currentNodeID: "execution", currentSection: "execution"},
		{name: "paragraph uses preceding section", currentNodeID: "operations", currentSection: "introduction"},
		{name: "later paragraph uses nearest section", currentNodeID: "tempo", currentSection: "execution"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			view := mustNewPageView(t, document, test.currentNodeID)

			if len(view.Sections) != 2 {
				t.Fatalf("section count = %d, want 2", len(view.Sections))
			}
			if view.Sections[0].ID != "introduction" || view.Sections[1].ID != "execution" {
				t.Errorf("section order = %#v", view.Sections)
			}
			for _, section := range view.Sections {
				if section.IsCurrent != (section.ID == test.currentSection) {
					t.Errorf(
						"section %q current = %t, want %t",
						section.ID,
						section.IsCurrent,
						section.ID == test.currentSection,
					)
				}
			}
		})
	}
}

func TestNewPageViewExcludesPublicationTableOfContentsFromSidebar(t *testing.T) {
	document := modelDocument()
	frontMatterID := models.ContentNodeID("fm-3-0@2025-03-21/front-matter")
	bodyID := models.ContentNodeID("fm-3-0@2025-03-21/body")
	document.ContentNodes = []models.ContentNode{
		{ID: frontMatterID, LogicalID: "front-matter", Kind: models.NodeKindFrontMatter, Sequence: 1},
		{
			ID:        "fm-3-0@2025-03-21/contents-1",
			ParentID:  frontMatterID,
			LogicalID: "contents-1",
			Kind:      models.NodeKindTableOfContents,
			Origin:    models.NodeOriginSourceGenerated,
			Sequence:  1,
			Title:     "Foundations of Operations",
		},
		{
			ID:        "fm-3-0@2025-03-21/contents-2",
			ParentID:  frontMatterID,
			LogicalID: "contents-2",
			Kind:      models.NodeKindTableOfContents,
			Origin:    models.NodeOriginSourceGenerated,
			Sequence:  2,
			Title:     "Generating and Applying Combat Power",
		},
		{ID: bodyID, LogicalID: "body", Kind: models.NodeKindBody, Sequence: 2},
		{
			ID:        "fm-3-0@2025-03-21/chapter-1",
			ParentID:  bodyID,
			LogicalID: "chapter-1",
			Kind:      models.NodeKindChapter,
			Sequence:  1,
			Title:     "Chapter 1",
		},
	}

	view := mustNewPageView(t, document, "")

	if len(view.Sections) != 1 || view.Sections[0].ID != "chapter-1" {
		t.Fatalf("sidebar sections = %#v, want only chapter-1", view.Sections)
	}
	if len(view.Nodes[0].Children) != 2 {
		t.Fatalf("front-matter children = %#v, want table-of-contents content retained", view.Nodes[0].Children)
	}
}

func TestNewPageViewRetainsStructuralNodesWithoutSourceText(t *testing.T) {
	document := modelDocument()
	bodyID := models.ContentNodeID("fm-3-0@2025-03-21/body")
	for index := range document.ContentNodes {
		document.ContentNodes[index].ParentID = bodyID
	}
	document.ContentNodes = append([]models.ContentNode{
		{
			ID:        bodyID,
			LogicalID: "body",
			Kind:      models.NodeKindBody,
			Sequence:  1,
			Title:     "Body",
		},
	}, document.ContentNodes...)

	view := mustNewPageView(t, document, "")

	if len(view.Nodes) != 1 {
		t.Fatalf("root node count = %d, want 1", len(view.Nodes))
	}
	if view.Nodes[0].ID != "body" || len(view.Nodes[0].Children) != 2 {
		t.Errorf("structural tree = %#v", view.Nodes[0])
	}
}

func TestNewPageViewBuildsExpandableSidebarTree(t *testing.T) {
	document := modelDocument()
	bodyID := models.ContentNodeID("fm-3-0@2025-03-21/body")
	chapterID := models.ContentNodeID("fm-3-0@2025-03-21/chapter-1")
	document.ContentNodes = []models.ContentNode{
		{ID: bodyID, LogicalID: "body", Kind: models.NodeKindBody, Sequence: 1},
		{ID: chapterID, ParentID: bodyID, LogicalID: "chapter-1", Kind: models.NodeKindChapter, Sequence: 1, Title: "Chapter 1"},
		{ID: "fm-3-0@2025-03-21/section-1", ParentID: chapterID, LogicalID: "section-1", Kind: models.NodeKindSection, Sequence: 1, Title: "First section"},
		{ID: "fm-3-0@2025-03-21/section-2", ParentID: chapterID, LogicalID: "section-2", Kind: models.NodeKindSection, Sequence: 2, Title: "Second section"},
		{ID: "fm-3-0@2025-03-21/detail", ParentID: "fm-3-0@2025-03-21/section-2", LogicalID: "detail", Kind: models.NodeKindParagraph, Sequence: 1, NormalizedText: "Detail."},
	}

	view := mustNewPageView(t, document, "detail")

	if len(view.Sections) != 1 || view.Sections[0].ID != "chapter-1" {
		t.Fatalf("sidebar roots = %#v, want chapter-1", view.Sections)
	}
	chapter := view.Sections[0]
	if !chapter.IsExpanded {
		t.Error("ancestor of current section is not initially expanded")
	}
	if len(chapter.Children) != 2 || chapter.Children[0].ID != "section-1" || chapter.Children[1].ID != "section-2" {
		t.Fatalf("chapter children = %#v, want the two sections", chapter.Children)
	}
	if !chapter.Children[1].IsCurrent {
		t.Errorf("nearest section is not current: %#v", chapter.Children)
	}
}

func TestNewPageViewOmitsUnnamedStructuralSidebarEntries(t *testing.T) {
	document := modelDocument()
	titlePageID := models.ContentNodeID("fm-3-0@2025-03-21/title-page")
	document.ContentNodes[0].ParentID = titlePageID
	document.ContentNodes[0].Sequence = 1
	document.ContentNodes = append([]models.ContentNode{
		{
			ID:        titlePageID,
			LogicalID: "title-page",
			Kind:      models.NodeKindTitlePage,
			Sequence:  1,
		},
	}, document.ContentNodes...)

	view := mustNewPageView(t, document, "")

	if len(view.Sections) != 1 || view.Sections[0].ID != "introduction" {
		t.Fatalf("sidebar sections = %#v, want only the named section", view.Sections)
	}
}

func TestNewPageViewPreservesExplicitListHierarchy(t *testing.T) {
	document := modelDocument()
	paragraphID := document.ContentNodes[1].ID
	document.ContentNodes[1].NormalizedText = "The capabilities include—"
	document.ContentNodes = append(document.ContentNodes,
		models.ContentNode{
			ID:        "fm-3-0@2025-03-21/operations/list",
			ParentID:  paragraphID,
			LogicalID: "operations-list",
			Kind:      models.NodeKindList,
			Sequence:  1,
		},
		models.ContentNode{
			ID:             "fm-3-0@2025-03-21/operations/list/item-1",
			ParentID:       "fm-3-0@2025-03-21/operations/list",
			LogicalID:      "operations-list-item-1",
			Kind:           models.NodeKindListItem,
			Sequence:       1,
			NormalizedText: "First capability.",
		},
		models.ContentNode{
			ID:             "fm-3-0@2025-03-21/operations/list/item-2",
			ParentID:       "fm-3-0@2025-03-21/operations/list",
			LogicalID:      "operations-list-item-2",
			Kind:           models.NodeKindListItem,
			Sequence:       2,
			NormalizedText: "Second capability.",
		},
	)

	view := mustNewPageView(t, document, "operations")
	paragraph := view.Nodes[1]

	if paragraph.Content != "The capabilities include—" {
		t.Errorf("paragraph content = %q", paragraph.Content)
	}
	if len(paragraph.Children) != 1 || paragraph.Children[0].Kind != models.NodeKindList {
		t.Fatalf("paragraph children = %#v, want one list", paragraph.Children)
	}
	items := paragraph.Children[0].Children
	if len(items) != 2 || items[0].Content != "First capability." || items[1].Content != "Second capability." {
		t.Errorf("list items = %#v", items)
	}
}

func TestNewPageViewMapsFigureImageAsset(t *testing.T) {
	document := modelDocument()
	figureID := models.ContentNodeID("fm-3-0@2025-03-21/figure-1-1")
	document.ContentNodes = append(document.ContentNodes, models.ContentNode{
		ID:        figureID,
		LogicalID: "figure-1-1",
		Kind:      models.NodeKindFigure,
		Sequence:  3,
		Label:     "1-1",
		Title:     "Operational framework",
	})
	document.Assets = []models.Asset{{
		ID:        "fm-3-0@2025-03-21/asset-figure-1-1",
		NodeID:    figureID,
		MediaType: "image/png",
		URI:       "/static/images/publications/fm-3-0/figure-1-1.png",
		Metadata:  json.RawMessage(`{"alt_text":"Operational framework diagram","width":640,"height":480}`),
	}}

	view := mustNewPageView(t, document, "figure-1-1")
	figure := view.Nodes[2]
	if figure.AssetURL != "/static/images/publications/fm-3-0/figure-1-1.png" {
		t.Errorf("figure asset URL = %q", figure.AssetURL)
	}
	if figure.AssetAlt != "Operational framework diagram" || figure.ImageWidth != 640 || figure.ImageHeight != 480 {
		t.Errorf("figure image metadata = %#v", figure)
	}
}

func TestNewPageViewOmitsSidebarSectionsWhenDocumentHasNone(t *testing.T) {
	document := modelDocument()
	document.ContentNodes = document.ContentNodes[1:]
	document.ContentNodes[0].Sequence = 1

	view := mustNewPageView(t, document, "operations")

	if len(view.Sections) != 0 {
		t.Errorf("sections = %#v, want none", view.Sections)
	}
}

func modelDocument() models.PublicationDocument {
	introductionID := models.ContentNodeID("fm-3-0@2025-03-21/introduction")
	operationsID := models.ContentNodeID("fm-3-0@2025-03-21/operations")
	return models.PublicationDocument{
		Publication: models.Publication{
			ID:                "fm-3-0",
			PublicationNumber: "FM 3-0",
			Title:             "Operations",
			Category:          "Field Manual",
			Summary:           "Army forces conduct operations.",
			ViewerAvailable:   true,
			Products: []models.Product{{
				Label:     "Download PDF",
				Format:    "PDF",
				URL:       "https://example.test/download",
				Available: true,
			}},
		},
		Version: models.PublicationVersion{
			ID: "fm-3-0@2025-03-21",
		},
		ContentNodes: []models.ContentNode{
			{
				ID:             introductionID,
				LogicalID:      "introduction",
				Kind:           models.NodeKindChapter,
				Sequence:       1,
				Title:          "Introduction",
				SourceText:     "Opening text.",
				NormalizedText: "Opening text.",
			},
			{
				ID:             operationsID,
				LogicalID:      "operations",
				Kind:           models.NodeKindParagraph,
				Sequence:       2,
				Title:          "Operations",
				SourceText:     "Body text.",
				NormalizedText: "Body text.",
			},
		},
		SourceSpans: []models.SourceSpan{
			{NodeID: operationsID, PageIndex: 4},
			{NodeID: introductionID, PageIndex: 0},
			{NodeID: operationsID, PageIndex: 2},
		},
	}
}

func mustNewPageView(
	t *testing.T,
	document models.PublicationDocument,
	currentNodeID models.LogicalNodeID,
) PageView {
	t.Helper()
	view, err := NewPageView(document, currentNodeID)
	if err != nil {
		t.Fatalf("NewPageView() returned an error: %v", err)
	}
	return view
}

func TestNewPageViewRejectsInvalidTrees(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*models.PublicationDocument)
	}{
		{
			name: "non-positive sequence",
			mutate: func(document *models.PublicationDocument) {
				document.ContentNodes[0].Sequence = 0
			},
		},
		{
			name: "duplicate sibling sequence",
			mutate: func(document *models.PublicationDocument) {
				document.ContentNodes[1].Sequence = document.ContentNodes[0].Sequence
			},
		},
		{
			name: "missing parent",
			mutate: func(document *models.PublicationDocument) {
				document.ContentNodes[0].ParentID = "missing"
			},
		},
		{
			name: "cycle",
			mutate: func(document *models.PublicationDocument) {
				document.ContentNodes[0].ParentID = document.ContentNodes[1].ID
				document.ContentNodes[1].ParentID = document.ContentNodes[0].ID
			},
		},
		{
			name: "duplicate ID",
			mutate: func(document *models.PublicationDocument) {
				document.ContentNodes[1].ID = document.ContentNodes[0].ID
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			document := modelDocument()
			test.mutate(&document)
			if _, err := NewPageView(document, ""); err == nil {
				t.Fatal("NewPageView() returned nil error")
			}
		})
	}
}

func TestNewPageViewOrdersSiblingsOnlyBySequence(t *testing.T) {
	document := modelDocument()
	document.ContentNodes[0], document.ContentNodes[1] = document.ContentNodes[1], document.ContentNodes[0]

	view := mustNewPageView(t, document, "")

	if view.Nodes[0].ID != "introduction" || view.Nodes[1].ID != "operations" {
		t.Errorf("root order = %q, %q; want sequence order", view.Nodes[0].ID, view.Nodes[1].ID)
	}
}

func TestNewPageViewMapsPayloads(t *testing.T) {
	document := modelDocument()
	document.ContentNodes[0].Kind = models.NodeKindGlossaryEntry
	document.ContentNodes[0].Payload = []byte(`{"term":"AO"}`)

	view := mustNewPageView(t, document, "")

	if view.Nodes[0].GlossaryTerm != "AO" {
		t.Errorf("glossary term = %q, want AO", view.Nodes[0].GlossaryTerm)
	}
}
