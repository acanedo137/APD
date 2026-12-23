package viewer

import (
	"regexp"
	"strconv"
	"strings"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

var leadingParagraphID = regexp.MustCompile(`^([A-Z]+-\d+|\d+[–-]\d+)\.\s+`)

// nodeClass returns the stable classes used to style and identify a rendered
// content node.
func nodeClass(node ContentNodeView, kindClass string) string {
	classes := make([]string, 0, 3)
	if node.IsCurrent {
		classes = append(classes, "publication-node-current")
	}
	classes = append(classes, "publication-node", kindClass)
	return strings.Join(classes, " ")
}

// nodeHeading returns the best available human-readable heading.
func nodeHeading(node ContentNodeView) string {
	if node.Title != "" {
		return node.Title
	}
	if node.Label != "" {
		return node.Label
	}
	switch node.Kind {
	case models.NodeKindCover:
		return "Cover"
	case models.NodeKindFrontMatter:
		return "Front matter"
	case models.NodeKindSummaryOfChange:
		return "Summary of change"
	case models.NodeKindTableOfContents:
		return "Contents"
	case models.NodeKindBody:
		return "Body"
	case models.NodeKindRearMatter:
		return "Rear matter"
	case models.NodeKindAuthentication:
		return "Authentication"
	default:
		return ""
	}
}

// glossaryHeading prefers the glossary payload's preserved term.
func glossaryHeading(node ContentNodeView) string {
	if node.GlossaryTerm != "" {
		return node.GlossaryTerm
	}
	return nodeHeading(node)
}

// citationHeading prefers the reference payload's preserved citation text.
func citationHeading(node ContentNodeView) string {
	if node.CitationText != "" {
		return node.CitationText
	}
	return nodeHeading(node)
}

// hasDistinctContent avoids repeating content that is identical to a heading.
func hasDistinctContent(node ContentNodeView) bool {
	content := strings.TrimSpace(node.Content)
	heading := strings.TrimSpace(nodeHeading(node))
	return content != "" && !strings.EqualFold(content, heading)
}

// paragraphIdentifier returns the publication's paragraph label, deriving it
// from legacy extracted text before falling back to the stable logical ID.
func paragraphIdentifier(node ContentNodeView) string {
	identifier := node.Label
	if identifier == "" {
		if match := leadingParagraphID.FindStringSubmatch(node.Content); len(match) > 1 {
			identifier = match[1]
		} else {
			identifier = node.ID
		}
	}
	return strings.TrimSuffix(identifier, ".")
}

// paragraphHeading combines the paragraph number and title into one heading,
// matching the way readers scan numbered military publication paragraphs.
func paragraphHeading(node ContentNodeView) string {
	identifier := paragraphIdentifier(node)
	if node.Title == "" || node.Title == node.Content {
		return identifier
	}
	return identifier + ". " + node.Title
}

// paragraphContent removes a legacy inline paragraph identifier after the
// renderer has promoted it into the paragraph heading.
func paragraphContent(node ContentNodeView) string {
	return leadingParagraphID.ReplaceAllString(node.Content, "")
}

// listHasLabels distinguishes source-numbered subdivisions from ordinary
// bullet lists. Labels are rendered verbatim because Army publications use
// markers such as "a.", "(1)", and "(a)" that HTML counters cannot express
// consistently at arbitrary nesting depths.
func listHasLabels(children []ContentNodeView) bool {
	for _, child := range children {
		if child.Label != "" {
			return true
		}
	}
	return false
}

// figureHeading includes the publication figure number in its caption.
func figureHeading(node ContentNodeView) string {
	if node.Label == "" {
		return nodeHeading(node)
	}
	if node.Title == "" || node.Title == node.Label {
		return "Figure " + node.Label
	}
	return "Figure " + node.Label + ". " + node.Title
}

// figureAlt uses extracted accessibility text when available and otherwise
// falls back to the concise human-readable figure caption.
func figureAlt(node ContentNodeView) string {
	if node.AssetAlt != "" {
		return node.AssetAlt
	}
	return figureHeading(node)
}

// spanValue converts a validated table span to an HTML attribute value.
func spanValue(value int) string {
	return strconv.Itoa(value)
}
