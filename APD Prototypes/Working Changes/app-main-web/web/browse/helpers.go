package browse

import (
	"errors"
	"fmt"
	"strings"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/catalog"
	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"github.com/a-h/templ"
)

func findFilter(groups []FilterGroupView, name string) FilterGroupView {
	for _, group := range groups {
		if group.Name == name {
			return group
		}
	}
	return FilterGroupView{Name: name, Label: name}
}

func externalLabel(external bool) string {
	if external {
		return " (opens external site in a new tab)"
	}
	return ""
}

func pillClass(selected bool) string {
	if selected {
		return "browse-pill browse-pill-selected"
	}
	return "browse-pill"
}

func statusBadgeClass(status models.CatalogStatus) string {
	switch status {
	case models.CatalogStatusActive:
		return "browse-status browse-status-active"
	case models.CatalogStatusInactive:
		return "browse-status browse-status-inactive"
	case models.CatalogStatusRescinded:
		return "browse-status browse-status-rescinded"
	default:
		return "browse-status browse-status-neutral"
	}
}

func externalAttributes(external bool) templ.Attributes {
	if !external {
		return nil
	}
	return templ.Attributes{"target": "_blank", "rel": "noopener noreferrer"}
}

func multiSelectSummary(group FilterGroupView) string {
	selected := 0
	for _, option := range group.Options {
		if option.Selected {
			selected++
		}
	}
	if selected == 0 {
		return "All " + strings.ToLower(group.Label)
	}
	if selected == 1 {
		for _, option := range group.Options {
			if option.Selected {
				return option.Label
			}
		}
	}
	return fmt.Sprintf("%d selected", selected)
}

func valueOrNotRecorded(value string) string {
	if value == "" {
		return "Not recorded"
	}
	return value
}

func isStatusAll(query catalog.Query) bool {
	return query.Explicit("status") && len(query.Statuses) == 0
}

func isAvailabilityAll(query catalog.Query) bool {
	return query.Explicit("availability") && len(query.Availability) == 0
}

func groupSlug(label string) string {
	slug := strings.ToLower(strings.TrimSpace(label))
	slug = strings.ReplaceAll(slug, "&", "")
	slug = strings.Join(strings.Fields(slug), "-")
	return slug
}

func invalidQueryMessage(err error) string {
	var fieldErr *catalog.FieldError
	if errors.As(err, &fieldErr) && fieldErr.Field != "" {
		return fmt.Sprintf("Check the selected Browse filters: %s has an invalid value. Other valid filters were preserved.", fieldLabel(fieldErr.Field))
	}
	return "Check the selected Browse filters and try again."
}

func fieldLabel(field string) string {
	switch field {
	case "q":
		return "Filter text"
	case "kind":
		return "Catalog item type"
	case "type":
		return "Publication or form type"
	case "collection":
		return "Collection"
	case "proponent":
		return "Proponent"
	case "status":
		return "Status"
	case "issued_from":
		return "Issued from"
	case "issued_to":
		return "Issued to"
	case "format":
		return "Format"
	case "access":
		return "Access"
	case "availability":
		return "Availability"
	case "sort":
		return "Sort"
	case "page":
		return "Page"
	default:
		return field
	}
}
