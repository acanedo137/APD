package browse

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
)

// PageView contains all template state for a Browse response.
type PageView struct {
	Query             catalog.Query
	Results           ResultsView
	Filters           []FilterGroupView
	PillGroups        []PillGroupView
	Chips             []ChipView
	ActiveFilterCount int
	HasFacetCounts    bool
}

// PillGroupView describes one prototype-style collection grouping of type
// filters.
type PillGroupView struct {
	Label   string
	Options []PillView
	Open    bool
}

// QueryParam is one name/value pair preserved as a hidden form input.
type QueryParam struct {
	Name  string
	Value string
}

// PillView describes one toggleable type filter link.
type PillView struct {
	Label    string
	Title    string
	URL      string
	Selected bool
}

// FilterGroupView describes one repeated-value Browse facet.
type FilterGroupView struct {
	Name     string
	Label    string
	Options  []OptionView
	Expanded bool
}

// OptionView describes one filter option and its selected state.
type OptionView struct {
	Value    string
	Label    string
	Count    *int64
	Selected bool
	Implicit bool
}

// ChipView describes one selected filter and the URL that removes it.
type ChipView struct {
	Label     string
	RemoveURL string
}

// ResultsView contains the replaceable mixed result region.
type ResultsView struct {
	Query        catalog.Query
	Items        []ResultView
	TotalItems   int
	TotalPages   int
	ErrorMessage string
	PreviousURL  string
	NextURL      string
}

// ResultView contains browser-facing state for one catalog item.
type ResultView struct {
	Item       models.CatalogItem
	DetailPath string
	DialogPath string
	ViewerPath string
	KindLabel  string
	DateLabel  string
	TypeLabel  string
	Actions    []ActionView
}

// ActionView describes one safe direct product action.
type ActionView struct {
	Label    string
	URL      string
	External bool
}

// NewPageView maps a query and repository page to template state.
func NewPageView(query catalog.Query, page catalog.Page, errorMessage string) PageView {
	items := make([]ResultView, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, ResultView{
			Item:       item,
			DetailPath: detailPath(item),
			DialogPath: dialogPath(item),
			ViewerPath: viewerPath(item),
			KindLabel:  kindLabel(item.Kind),
			DateLabel:  dateLabel(item.IssuedDate),
			TypeLabel:  metadataLabel(item.Type),
			Actions:    resultActions(item),
		})
	}
	results := ResultsView{Query: query, Items: items, TotalItems: page.TotalItems, TotalPages: page.TotalPages, ErrorMessage: errorMessage}
	returnURL := query.URL()
	for index := range results.Items {
		results.Items[index].DetailPath = withReturnURL(results.Items[index].DetailPath, returnURL)
		results.Items[index].DialogPath = withReturnURL(results.Items[index].DialogPath, returnURL)
	}
	if errorMessage == "" && query.Page > 1 {
		previous := query
		previous.Page--
		results.PreviousURL = previous.URL()
	}
	if errorMessage == "" && query.Page < page.TotalPages {
		next := query
		next.Page++
		results.NextURL = next.URL()
	}
	filters := filterGroups(query, page.Facets)
	hasCounts := slices.ContainsFunc(filters, func(group FilterGroupView) bool {
		return slices.ContainsFunc(group.Options, func(option OptionView) bool { return option.Count != nil })
	})
	pills := pillGroups(query, page.Facets.Types)
	chips := selectedChips(query, filters, pills)
	return PageView{
		Query:             query,
		Results:           results,
		Filters:           filters,
		PillGroups:        pills,
		Chips:             chips,
		ActiveFilterCount: len(chips),
		HasFacetCounts:    hasCounts,
	}
}

// DetailView contains shared catalog metadata for a dialog fragment.
type DetailView struct {
	Item       models.CatalogItem
	HeadingID  string
	KindLabel  string
	TypeLabel  string
	DateLabel  string
	DetailPath string
	ViewerPath string
	Actions    []ActionView
}

// NewDetailView maps a catalog item to the progressive detail fragment.
func NewDetailView(item models.CatalogItem) DetailView {
	return DetailView{
		Item:       item,
		HeadingID:  "browse-detail-heading",
		KindLabel:  kindLabel(item.Kind),
		TypeLabel:  metadataLabel(item.Type),
		DateLabel:  dateLabel(item.IssuedDate),
		DetailPath: detailPath(item),
		ViewerPath: viewerPath(item),
		Actions:    resultActions(item),
	}
}

func viewerPath(item models.CatalogItem) string {
	if item.Kind != models.CatalogItemKindPublication || item.Access != models.CatalogAccessPublic {
		return ""
	}
	for _, product := range item.Products {
		if product.Available && !product.External && !product.CACRestricted && product.ID != "" && product.BlobKey != "" && (strings.EqualFold(product.Format, "pdf") || strings.EqualFold(product.Format, "pdf-f")) {
			return navigation.PublicationPDFViewerPath(models.PublicationID(item.ID))
		}
	}
	return ""
}

func detailPath(item models.CatalogItem) string {
	if item.Kind == models.CatalogItemKindForm {
		return navigation.FormPath(item.ID)
	}
	return navigation.PublicationPath(models.PublicationID(item.ID))
}

func dialogPath(item models.CatalogItem) string {
	return "/browse/" + string(item.Kind) + "/" + url.PathEscape(item.ID) + "/detail"
}

func withReturnURL(path, returnURL string) string {
	values := make(url.Values)
	values.Set("return", returnURL)
	return path + "?" + values.Encode()
}

func kindLabel(kind models.CatalogItemKind) string {
	if kind == models.CatalogItemKindForm {
		return "Form"
	}
	return "Publication"
}

func dateLabel(value *time.Time) string {
	if value == nil {
		return "Not recorded"
	}
	return value.Format("Jan 2, 2006")
}

func metadataLabel(value string) string {
	switch value {
	case models.CatalogValueUnknown:
		return "Unknown"
	case models.CatalogValueNotRecorded:
		return "Not recorded"
	default:
		return strings.ToUpper(strings.ReplaceAll(value, "_", " "))
	}
}

func displayMetadataLabel(value string) string {
	switch value {
	case string(models.CatalogAccessPublic):
		return "Public"
	case string(models.CatalogAccessRestricted):
		return "Restricted"
	case string(models.CatalogAvailabilityAvailable):
		return "Available"
	case string(models.CatalogAvailabilityUnavailable):
		return "Unavailable"
	case models.CatalogValueUnknown:
		return "Unknown"
	case models.CatalogValueNotRecorded:
		return "Not recorded"
	default:
		words := strings.Fields(strings.ReplaceAll(value, "_", " "))
		for index, word := range words {
			if len(word) > 0 {
				words[index] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
			}
		}
		return strings.Join(words, " ")
	}
}

func resultCountLabel(total int) string {
	if total == 1 {
		return "1 catalog item"
	}
	return fmt.Sprintf("%d catalog items", total)
}

// filterGroups builds the sidebar controls in display order. It hides only
// unselected proponents with a confirmed zero count, so users can still remove
// an applied proponent even if it no longer matches.
func filterGroups(query catalog.Query, facets catalog.Facets) []FilterGroupView {
	proponents := slices.DeleteFunc(selectedOptions(facets.Proponents, query.Proponents), func(option OptionView) bool {
		return !option.Selected && option.Count != nil && *option.Count == 0
	})
	return []FilterGroupView{
		{Name: "kind", Label: "Catalog item type", Options: selectedOptions(facets.Kinds, kindStrings(query.Kinds))},
		{Name: "proponent", Label: "Proponent", Options: proponents, Expanded: true},
		{Name: "status", Label: "Status", Options: selectedOptionsWithImplicit(facets.Statuses, statusStrings(query.Statuses), !query.Explicit("status"), string(models.CatalogStatusActive))},
		{Name: "format", Label: "Format", Options: selectedOptions(facets.Formats, query.Formats)},
		{Name: "access", Label: "Access", Options: selectedOptions(facets.Access, accessStrings(query.Access))},
		{Name: "availability", Label: "Availability", Options: selectedOptionsWithImplicit(facets.Availability, availabilityStrings(query.Availability), !query.Explicit("availability"), string(models.CatalogAvailabilityAvailable))},
	}
}

func pillGroups(query catalog.Query, options []catalog.FacetOption) []PillGroupView {
	groups := []PillGroupView{
		{Label: "Forms", Open: true},
		{Label: "Administrative", Open: true},
		{Label: "Doctrine & Training"},
		{Label: "Technical"},
		{Label: "Strategic & Other"},
	}
	for _, option := range options {
		index := typeGroup(option.Value)
		updated := query.WithoutPage()
		selected := slices.Contains(query.Types, option.Value)
		if selected {
			updated.Types = removeValue(updated.Types, option.Value)
			groups[index].Open = true
		} else {
			// Pills are a compact single-type navigation surface. Repeated type
			// selections remain supported by the query contract and copied URLs,
			// but replacing here keeps the rendered link graph finite and legible.
			updated.Types = []string{option.Value}
		}
		groups[index].Options = append(groups[index].Options, PillView{Label: option.Label, Title: typeTitle(option.Value, option.Label), URL: updated.URL(), Selected: selected})
	}
	return groups
}

func typeGroup(value string) int {
	if _, ok := models.LookupFormCategoryByFormType(value); ok {
		return 0
	}
	if value == "sd" {
		return 4
	}
	metadata, ok := models.LookupPublicationType(value)
	if !ok {
		return 4
	}
	switch metadata.Collection {
	case models.PublicationCollectionAdministrative:
		return 1
	case models.PublicationCollectionDoctrine:
		return 2
	case models.PublicationCollectionTechnical, models.PublicationCollectionEngineering, models.PublicationCollectionMedical:
		return 3
	default:
		return 4
	}
}

func typeTitle(value, fallback string) string {
	if metadata, ok := models.LookupPublicationType(value); ok && metadata.Heading != "" {
		return metadata.Heading
	}
	switch value {
	case "da_form":
		return "Department of the Army Forms"
	case "da_label":
		return "Department of the Army Labels"
	case "da_poster":
		return "Department of the Army Posters"
	default:
		return fallback
	}
}

func resultActions(item models.CatalogItem) []ActionView {
	if item.Access != models.CatalogAccessPublic {
		return nil
	}
	actions := make([]ActionView, 0, len(item.Products))
	for _, product := range item.Products {
		if !product.Available || product.CACRestricted {
			continue
		}
		format := strings.ToLower(product.Format)
		url := ""
		if product.External {
			if product.URL == "" {
				continue
			}
			url = product.URL
		} else if product.BlobKey != "" && product.ID != "" && (format == "pdf" || format == "epub") {
			if item.Kind == models.CatalogItemKindForm {
				url = navigation.FormDownloadPath(item.ID, format, product.ID)
			} else {
				url = navigation.PublicationDownloadPath(models.PublicationID(item.ID), format, product.ID)
			}
		}
		if url == "" {
			continue
		}
		label := productActionLabel(product.Label, product.Format)
		actions = append(actions, ActionView{Label: label, URL: url, External: product.External})
	}
	return actions
}

func productActionLabel(label, format string) string {
	text := strings.TrimSpace(label)
	if text == "" {
		text = strings.ToUpper(strings.TrimSpace(format))
	}
	if text == "" {
		return "Open file"
	}
	lower := strings.ToLower(text)
	if strings.HasPrefix(lower, "open ") || strings.HasPrefix(lower, "download ") || strings.HasPrefix(lower, "view ") {
		return text
	}
	return "Open " + text
}

// selectedOptions marks applied values and appends any missing selections so
// they remain visible and removable, even without a count or a display label.
func selectedOptions(options []catalog.FacetOption, selected []string) []OptionView {
	result := make([]OptionView, 0, len(options)+len(selected))
	offered := make(map[string]bool, len(options))
	for _, option := range options {
		offered[option.Value] = true
		result = append(result, OptionView{Value: option.Value, Label: option.Label, Count: option.Count, Selected: slices.Contains(selected, option.Value)})
	}
	for _, value := range selected {
		if !offered[value] {
			result = append(result, OptionView{Value: value, Label: value, Selected: true})
		}
	}
	return result
}

// optionLabel adds a computed count to the displayed label without changing the
// submitted value or the plain label used by removal chips.
func optionLabel(option OptionView) string {
	if option.Count == nil {
		return option.Label
	}
	return fmt.Sprintf("%s (%d)", option.Label, *option.Count)
}

func selectedOptionsWithImplicit(options []catalog.FacetOption, selected []string, implicit bool, defaultValue string) []OptionView {
	result := selectedOptions(options, selected)
	for index := range result {
		result[index].Implicit = implicit && result[index].Value == defaultValue
	}
	return result
}

func selectedChips(query catalog.Query, groups []FilterGroupView, pillGroups []PillGroupView) []ChipView {
	chips := make([]ChipView, 0)
	if query.Text != "" {
		updated := query.WithoutPage()
		updated.Text = ""
		chips = append(chips, ChipView{Label: "Search: " + query.Text, RemoveURL: updated.URL()})
	}
	if query.Explicit("status") && len(query.Statuses) == 0 {
		chips = append(chips, ChipView{Label: "Status: All statuses", RemoveURL: query.WithoutPage().ResetFacet("status").URL()})
	}
	if query.Explicit("availability") && len(query.Availability) == 0 {
		chips = append(chips, ChipView{Label: "Availability: All availability", RemoveURL: query.WithoutPage().ResetFacet("availability").URL()})
	}
	for _, group := range groups {
		for _, option := range group.Options {
			if !option.Selected || implicitDefault(query, group.Name, option.Value) {
				continue
			}
			updated := removeFacetValue(query.WithoutPage(), group.Name, option.Value)
			chips = append(chips, ChipView{Label: group.Label + ": " + option.Label, RemoveURL: updated.URL()})
		}
	}
	for _, collection := range query.Collections {
		updated := removeFacetValue(query.WithoutPage(), "collection", collection)
		chips = append(chips, ChipView{Label: "Collection: " + displayMetadataLabel(collection), RemoveURL: updated.URL()})
	}
	for _, group := range pillGroups {
		for _, pill := range group.Options {
			if pill.Selected {
				chips = append(chips, ChipView{Label: "Type: " + pill.Label, RemoveURL: pill.URL})
			}
		}
	}
	if query.IssuedFrom != "" {
		updated := query.WithoutPage()
		updated.IssuedFrom = ""
		chips = append(chips, ChipView{Label: "Issued from: " + query.IssuedFrom, RemoveURL: updated.URL()})
	}
	if query.IssuedTo != "" {
		updated := query.WithoutPage()
		updated.IssuedTo = ""
		chips = append(chips, ChipView{Label: "Issued to: " + query.IssuedTo, RemoveURL: updated.URL()})
	}
	return chips
}

func implicitDefault(query catalog.Query, name, value string) bool {
	if query.Explicit(name) {
		return false
	}
	return name == "status" && value == string(models.CatalogStatusActive) ||
		name == "availability" && value == string(models.CatalogAvailabilityAvailable)
}

func removeFacetValue(query catalog.Query, name, value string) catalog.Query {
	switch name {
	case "kind":
		query.Kinds = removeValue(query.Kinds, models.CatalogItemKind(value))
	case "type":
		query.Types = removeValue(query.Types, value)
	case "collection":
		query.Collections = removeValue(query.Collections, value)
	case "proponent":
		query.Proponents = removeValue(query.Proponents, value)
	case "status":
		query.Statuses = removeValue(query.Statuses, models.CatalogStatus(value))
		if len(query.Statuses) == 0 {
			query = query.ResetFacet("status")
		}
	case "format":
		query.Formats = removeValue(query.Formats, value)
	case "access":
		query.Access = removeValue(query.Access, models.CatalogAccess(value))
	case "availability":
		query.Availability = removeValue(query.Availability, models.CatalogAvailability(value))
		if len(query.Availability) == 0 {
			query = query.ResetFacet("availability")
		}
	}
	return query
}

func sortHiddenParams(query catalog.Query) []QueryParam {
	values := query.WithoutPage().Values()
	values.Del("sort")
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	params := make([]QueryParam, 0, len(keys))
	for _, key := range keys {
		for _, value := range values[key] {
			params = append(params, QueryParam{Name: key, Value: value})
		}
	}
	return params
}

func removeValue[T comparable](values []T, remove T) []T {
	result := make([]T, 0, len(values))
	for _, value := range values {
		if value != remove {
			result = append(result, value)
		}
	}
	return result
}

func kindStrings(values []models.CatalogItemKind) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}

func statusStrings(values []models.CatalogStatus) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}

func accessStrings(values []models.CatalogAccess) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}

func availabilityStrings(values []models.CatalogAvailability) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}
