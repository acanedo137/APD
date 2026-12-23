package home

import (
	"crypto/sha256"
	"fmt"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
	"code.cdso.army.mil/ai2c/armypubs/app/web/navigation"
)

// PageView contains the presentation data for the homepage.
type PageView struct {
	PageTitle         string
	Notices           []NoticeView
	PublishingActions []PublishingActionView
	TopForms          []TopFormView
	ResourceGroups    []ResourceGroupView
}

// PublishingActionView contains one publishing action and its canonical detail
// destination. DetailPath falls back to the publication collection when a
// historic action has no stable publication record.
type PublishingActionView struct {
	models.PublishingAction
	DetailPath string
}

// TopFormView contains one top form and its canonical detail path.
type TopFormView struct {
	Form       models.Form
	DetailPath string
}

// NoticeView contains presentation-safe notice values and accessibility state.
// Role becomes "alert" only for warning/error notices so routine editorial
// information does not interrupt assistive-technology users.
type NoticeView struct {
	DismissalID string
	Heading     string
	Body        string
	BorderClass string
	Role        string
}

// ResourceGroupView contains a resource group and its valid HTML heading ID.
type ResourceGroupView struct {
	HeadingID string
	Title     string
	Links     []models.ResourceLink
}

// NewPageView maps curated homepage content to isolated template state. It
// copies nested link data before rendering so presentation code cannot mutate a
// catalog-owned content aggregate.
func NewPageView(content models.HomeContent) PageView {
	return PageView{
		PageTitle:         "Army Publishing Directorate",
		Notices:           newNoticeViews(content.Notices),
		PublishingActions: newPublishingActionViews(content.PublishingActions),
		TopForms:          newTopFormViews(content.TopForms),
		ResourceGroups:    cloneResourceGroups(content.ResourceGroups),
	}
}

func newPublishingActionViews(actions []models.PublishingAction) []PublishingActionView {
	views := make([]PublishingActionView, 0, len(actions))
	for _, action := range actions {
		path := "/publications"
		if action.PublicationID != "" {
			path = navigation.PublicationPath(action.PublicationID)
		}
		views = append(views, PublishingActionView{PublishingAction: action, DetailPath: path})
	}
	return views
}

func newTopFormViews(forms []models.Form) []TopFormView {
	views := make([]TopFormView, 0, len(forms))
	for _, form := range forms {
		views = append(views, TopFormView{Form: form, DetailPath: navigation.FormPath(form.ID)})
	}
	return views
}

func newNoticeViews(notices []models.HomeNotice) []NoticeView {
	views := make([]NoticeView, 0, len(notices))
	for _, notice := range notices {
		digest := sha256.Sum256([]byte(notice.Kind + "\x00" + notice.Heading + "\x00" + notice.Body))
		view := NoticeView{
			DismissalID: fmt.Sprintf("%x", digest[:8]),
			Heading:     notice.Heading,
			Body:        notice.Body,
			BorderClass: "border-[#2878a0]",
			Role:        "status",
		}
		switch notice.Kind {
		case "error":
			view.BorderClass = "border-[#b50909]"
			view.Role = "alert"
		case "warning":
			view.BorderClass = "border-army-gold"
			view.Role = "alert"
		}
		views = append(views, view)
	}

	return views
}

func cloneResourceGroups(groups []models.HomeResourceGroup) []ResourceGroupView {
	cloned := make([]ResourceGroupView, len(groups))
	for index, group := range groups {
		cloned[index] = ResourceGroupView{
			HeadingID: fmt.Sprintf("resource-group-%d", index+1),
			Title:     group.Title,
			Links:     append([]models.ResourceLink(nil), group.Links...),
		}
	}

	return cloned
}
