package officialdocs

import (
	"net/url"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	domain "code.cdso.army.mil/ai2c/armypubs/app/internal/officialdocs"
)

// GuidancePageView contains presentation state for the Principal Officials'
// Guidance page. RestrictedAccess controls browser messaging only; it does not
// grant, deny, or test access to the linked authoritative product.
type GuidancePageView struct {
	Query            domain.GuidanceQuery
	Items            []models.Guidance
	Proponents       []domain.GuidanceProponent
	RestrictedAccess bool
	ErrorMessage     string
}

// NewGuidancePageView builds the presentation view model for the guidance page.
func NewGuidancePageView(
	query domain.GuidanceQuery,
	page domain.GuidancePage,
	restrictedAccess bool,
	errorMessage string,
) GuidancePageView {
	return GuidancePageView{
		Query:            query,
		Items:            append([]models.Guidance(nil), page.Items...),
		Proponents:       append([]domain.GuidanceProponent(nil), page.Proponents...),
		RestrictedAccess: restrictedAccess,
		ErrorMessage:     errorMessage,
	}
}

func guidanceURL(category domain.GuidanceCategory, proponent string) string {
	values := url.Values{}
	if category != domain.GuidanceAll {
		values.Set("category", string(category))
	}
	if proponent != "" {
		values.Set("proponent", proponent)
	}
	if len(values) == 0 {
		return "/resources/guidance"
	}
	return "/resources/guidance?" + values.Encode()
}
