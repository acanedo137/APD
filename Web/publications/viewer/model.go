package viewer

import (
	"encoding/json"
	"strings"
	"time"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
	webpublications "code.cdso.army.mil/ai2c/armypubs/app/web/publications"
)

// PageView contains the publication metadata, ordered content tree, and sidebar
// navigation needed to render a complete reader page. Nodes and Sections are
// separate projections of the same validated document tree because content
// rendering and navigable structure have different  rules (for now).
type PageView struct {
	PageTitle   string
	Publication webpublications.PublicationView
	Nodes       []ContentNodeView
	Sections    []SidebarSectionView
}

// PDFPageView contains publication metadata and same-origin URLs needed by the
// integrated PDF reader.
type PDFPageView struct {
	// PageTitle is the browser document title for the PDF reader page.
	PageTitle string
	// Publication holds display metadata and viewer/download paths for the record.
	Publication webpublications.PublicationView
	// SourcePath is the same-origin inline PDF endpoint fetched by pdf.js.
	SourcePath string
	// DownloadPath is the direct attachment download URL for the selected PDF product.
	DownloadPath string
	// InitialPage is the validated 1-based page number requested via `?page=`.
	InitialPage int
	// InitialFind is the normalized text search query requested via `?find=`.
	InitialFind string
}

// NewPDFPageView builds the integrated PDF reader view for publication.
// Non-positive initialPage values default to page 1.
func NewPDFPageView(publication webpublications.PublicationView, initialPage int, initialFind string) PDFPageView {
	if initialPage < 1 {
		initialPage = 1
	}
	downloadPath := ""
	for _, product := range publication.Products {
		if product.ID == publication.PDFProductID {
			downloadPath = product.URL
			break
		}
	}
	return PDFPageView{
		PageTitle:    publication.Number + " PDF — " + publication.Title,
		Publication:  publication,
		SourcePath:   navigation.PublicationPDFSourcePath(publication.ID, publication.PDFProductID),
		DownloadPath: downloadPath,
		InitialPage:  initialPage,
		InitialFind:  initialFind,
	}
}

// ContentNodeView is one recursively rendered item in the publication tree.
// It contains presentation-ready values decoded from a ContentNode and
// optional Asset so templates do not inspect raw JSON payloads or construct
// stable reader links.
type ContentNodeView struct {
	ID              string
	Kind            models.NodeKind
	Origin          models.NodeOrigin
	Label           string
	Title           string
	Content         string
	Path            string
	HeadingLevel    int
	IsCurrent       bool
	IsSection       bool
	GlossaryTerm    string
	CitationText    string
	AssetURL        string
	AssetAlt        string
	ImageWidth      int
	ImageHeight     int
	TableCellHeader bool
	RowSpan         int
	ColumnSpan      int
	Children        []ContentNodeView
}

// SidebarSectionView describes one recursively nested structural link in the
// publication sidebar. IsExpanded retains the path to the current section while
// leaving unrelated branches collapsed for a scannable initial reader view.
type SidebarSectionView struct {
	ID         string
	Heading    string
	IsCurrent  bool
	IsExpanded bool
	Children   []SidebarSectionView
}

type glossaryPayload struct {
	Term string `json:"term"`
}

type referencePayload struct {
	CitationText string `json:"citation_text"`
}

type tableCellPayload struct {
	Header     bool `json:"header"`
	RowSpan    int  `json:"row_span"`
	ColumnSpan int  `json:"column_span"`
}

type imageAssetMetadata struct {
	AltText string `json:"alt_text"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
}

// NewPageView converts a canonical publication document into validated,
// recursive viewer data. It uses explicit sequence values for tree order and
// derives the current sidebar ancestor from the requested logical node. Invalid
// tree structure is returned as an error rather than hidden by an arbitrary
// ordering fallback.
func NewPageView(
	document models.PublicationDocument,
	currentNodeID models.LogicalNodeID,
) (PageView, error) {
	orderedRoots, parentByID, err := models.OrderedContentTree(document.ContentNodes)
	if err != nil {
		return PageView{}, err
	}

	currentSectionID := currentSidebarSectionID(
		document.ContentNodes,
		parentByID,
		currentNodeID,
	)
	assetByNode := firstImageAssetByNode(document.Assets)
	nodeViews := make([]ContentNodeView, 0, len(orderedRoots))
	for _, node := range orderedRoots {
		nodeViews = append(nodeViews, newContentNodeView(
			node,
			2,
			document.Publication.ID,
			currentNodeID,
			assetByNode,
		))
	}
	if currentNodeID == "" {
		currentSectionID = firstSidebarSectionID(nodeViews)
	}

	publicationValue := document.Publication
	publicationView := webpublications.NewPublicationView(publicationValue)
	publicationView.ViewerAvailable = true
	publicationView.Revisions = make([]webpublications.RevisionView, 0, len(document.RevisionEvents))
	for _, revision := range document.RevisionEvents {
		publicationView.Revisions = append(publicationView.Revisions, webpublications.RevisionView{
			Date: revision.RevisionDate.Format(time.DateOnly),
			Kind: revision.RevisionKind,
		})
	}
	publicationView.Relationships = make([]webpublications.RelationshipView, 0, len(document.Relationships))
	for _, relationship := range document.Relationships {
		path := relationship.TargetURI
		if path == "" && relationship.TargetPublicationID != "" {
			path = navigation.PublicationPath(relationship.TargetPublicationID)
		}
		publicationView.Relationships = append(publicationView.Relationships, webpublications.RelationshipView{
			Kind:  string(relationship.Kind),
			Label: relationship.DisplayText,
			URL:   path,
		})
	}
	return PageView{
		PageTitle:   publicationValue.PublicationNumber + " — " + publicationValue.Title,
		Publication: publicationView,
		Nodes:       nodeViews,
		Sections:    sidebarSections(nodeViews, currentSectionID),
	}, nil
}

func newContentNodeView(
	treeNode *models.ContentTreeNode,
	headingLevel int,
	publicationID models.PublicationID,
	currentNodeID models.LogicalNodeID,
	assetByNode map[models.ContentNodeID]models.Asset,
) ContentNodeView {
	node := treeNode.Node
	view := ContentNodeView{
		ID:           string(node.LogicalID),
		Kind:         node.Kind,
		Origin:       node.Origin,
		Label:        node.Label,
		Title:        node.Title,
		Content:      node.NormalizedText,
		Path:         navigation.ContentNodePath(publicationID, node.LogicalID),
		HeadingLevel: min(headingLevel, 6),
		IsCurrent:    node.LogicalID == currentNodeID,
		IsSection:    isSidebarSection(node.Kind) && hasSidebarHeading(node.Title, node.Label),
		RowSpan:      1,
		ColumnSpan:   1,
		Children:     make([]ContentNodeView, 0, len(treeNode.Children)),
	}
	decodeNodePayload(node, &view)
	if asset, exists := assetByNode[node.ID]; exists {
		view.AssetURL = asset.URI
		var metadata imageAssetMetadata
		if json.Unmarshal(asset.Metadata, &metadata) == nil {
			view.AssetAlt = metadata.AltText
			view.ImageWidth = metadata.Width
			view.ImageHeight = metadata.Height
		}
	}
	for _, child := range treeNode.Children {
		view.Children = append(view.Children, newContentNodeView(
			child,
			headingLevel+1,
			publicationID,
			currentNodeID,
			assetByNode,
		))
	}
	return view
}

func firstImageAssetByNode(assets []models.Asset) map[models.ContentNodeID]models.Asset {
	byNode := make(map[models.ContentNodeID]models.Asset)
	for _, asset := range assets {
		if asset.NodeID == "" || !strings.HasPrefix(asset.MediaType, "image/") {
			continue
		}
		if _, exists := byNode[asset.NodeID]; !exists {
			byNode[asset.NodeID] = asset
		}
	}
	return byNode
}

func decodeNodePayload(node models.ContentNode, view *ContentNodeView) {
	switch node.Kind {
	case models.NodeKindGlossaryEntry:
		var payload glossaryPayload
		if json.Unmarshal(node.Payload, &payload) == nil {
			view.GlossaryTerm = payload.Term
		}
	case models.NodeKindReferenceEntry:
		var payload referencePayload
		if json.Unmarshal(node.Payload, &payload) == nil {
			view.CitationText = payload.CitationText
		}
	case models.NodeKindTableCell:
		var payload tableCellPayload
		if json.Unmarshal(node.Payload, &payload) == nil {
			view.TableCellHeader = payload.Header
			if payload.RowSpan > 0 {
				view.RowSpan = payload.RowSpan
			}
			if payload.ColumnSpan > 0 {
				view.ColumnSpan = payload.ColumnSpan
			}
		}
	}
}

// isSidebarSection identifies authored divisions that belong in the app's
// outline. A publication's own table of contents is rendered as content, but
// excluded here so extracted TOC chunks do not become a second navigation
// hierarchy.
func isSidebarSection(kind models.NodeKind) bool {
	switch kind {
	case models.NodeKindCover,
		models.NodeKindSummary,
		models.NodeKindSummaryOfChange,
		models.NodeKindTitlePage,
		models.NodeKindListOfTables,
		models.NodeKindListOfFigures,
		models.NodeKindPart,
		models.NodeKindChapter,
		models.NodeKindSection,
		models.NodeKindRearMatter,
		models.NodeKindAppendix,
		models.NodeKindReferenceSection,
		models.NodeKindGlossary,
		models.NodeKindIndex,
		models.NodeKindAuthentication:
		return true
	default:
		return false
	}
}

// hasSidebarHeading prevents structural extraction fragments with no reader-
// facing name from becoming empty outline entries. Their named descendants are
// still promoted by sidebarSectionTree.
func hasSidebarHeading(title, label string) bool {
	return strings.TrimSpace(title) != "" || strings.TrimSpace(label) != ""
}

func currentSidebarSectionID(
	nodes []models.ContentNode,
	parentByID map[models.ContentNodeID]models.ContentNodeID,
	currentNodeID models.LogicalNodeID,
) models.LogicalNodeID {
	byLogicalID := make(map[models.LogicalNodeID]models.ContentNode, len(nodes))
	byID := make(map[models.ContentNodeID]models.ContentNode, len(nodes))
	for _, node := range nodes {
		byLogicalID[node.LogicalID] = node
		byID[node.ID] = node
	}
	if currentNodeID != "" {
		node, exists := byLogicalID[currentNodeID]
		for exists {
			if isSidebarSection(node.Kind) && hasSidebarHeading(node.Title, node.Label) {
				return node.LogicalID
			}
			parentID := parentByID[node.ID]
			node, exists = byID[parentID]
		}
		return ""
	}
	for _, node := range nodes {
		if isSidebarSection(node.Kind) && hasSidebarHeading(node.Title, node.Label) {
			return node.LogicalID
		}
	}
	return ""
}

func sidebarSections(
	nodes []ContentNodeView,
	currentSectionID models.LogicalNodeID,
) []SidebarSectionView {
	return sidebarSectionTree(nodes, currentSectionID)
}

func sidebarSectionTree(
	nodes []ContentNodeView,
	currentSectionID models.LogicalNodeID,
) []SidebarSectionView {
	sections := make([]SidebarSectionView, 0)
	for _, node := range nodes {
		children := sidebarSectionTree(node.Children, currentSectionID)
		if node.IsSection {
			heading := strings.TrimSpace(node.Title)
			if heading == "" {
				heading = strings.TrimSpace(node.Label)
			}
			section := SidebarSectionView{
				ID:        node.ID,
				Heading:   heading,
				IsCurrent: models.LogicalNodeID(node.ID) == currentSectionID,
				Children:  children,
			}
			section.IsExpanded = section.IsCurrent || sidebarContainsCurrent(children)
			sections = append(sections, section)
			continue
		}
		sections = append(sections, children...)
	}
	return sections
}

// sidebarContainsCurrent reports whether a branch contains the active section.
// It lets the initial render expose the reader's location without opening
// unrelated branches.
func sidebarContainsCurrent(sections []SidebarSectionView) bool {
	for _, section := range sections {
		if section.IsCurrent || sidebarContainsCurrent(section.Children) {
			return true
		}
	}
	return false
}

func firstSidebarSectionID(nodes []ContentNodeView) models.LogicalNodeID {
	for _, node := range nodes {
		if node.IsSection {
			return models.LogicalNodeID(node.ID)
		}
		if id := firstSidebarSectionID(node.Children); id != "" {
			return id
		}
	}
	return ""
}
