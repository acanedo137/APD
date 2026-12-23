package common

// NavigationItem describes one canonical primary-navigation destination.
type NavigationItem struct {
	Label    string
	Path     string
	Heading  bool
	Children []NavigationItem
	Groups   []NavigationGroup
}

// NavigationGroup is one labeled column in a legacy-style mega-menu.
type NavigationGroup struct {
	Label string
	Items []NavigationItem
}

var primaryNavigation = [...]NavigationItem{
	{Label: "Home", Path: "/"},
	{Label: "Browse", Path: "/browse"},
	{
		Label: "Forms",
		Path:  "/browse?availability=all&kind=form",
		Groups: []NavigationGroup{
			{Label: "DA Forms/Labels/Posters", Items: []NavigationItem{
				{Label: "DA Forms", Path: "/browse?availability=all&type=da_form"},
				{Label: "DA Labels", Path: "/browse?availability=all&type=da_label"},
				{Label: "DA Poster", Path: "/browse?availability=all&type=da_poster"},
			}},
		},
	},
	{
		Label: "Publications",
		Path:  "/browse?availability=all&kind=publication",
		Groups: []NavigationGroup{
			{Label: "Administrative", Items: []NavigationItem{
				{Label: "Administrative Series Collection", Path: "/browse?availability=all&collection=administrative"},
				{Label: "AL - Army ALARACT Messages", Path: "/browse?availability=all&sort=date&type=alaract"},
				{Label: "Army Dir - Army Directives", Path: "/browse?availability=all&type=army_directive"},
				{Label: "AR - Army Regulations", Path: "/browse?availability=all&type=ar"},
				{Label: "AGO - Army General Orders (Active)", Path: "/browse?availability=all&type=ago"},
				{Label: "AGO - Army General Orders (Inactive)", Path: "/browse?availability=all&sort=date&status=inactive&type=ago"},
				{Label: "DA Memo - Memorandums", Path: "/browse?availability=all&type=da_memo"},
				{Label: "HQDA Policy Notices", Path: "/browse?availability=all&type=hqda_policy_notice"},
				{Label: "PAM - DA Pamphlets", Path: "/browse?availability=all&type=pam"},
				{Label: "Proponent Policy Memorandum", Path: "/browse?availability=all&type=ppm"},
			}},
			{Label: "Technical & Equipment", Items: []NavigationItem{
				{Label: "EM - Electronic Media", Path: "/browse?availability=all&type=em"},
				{Label: "FT - Firing Tables", Path: "/browse?availability=all&type=ft"},
				{Label: "LO - Lubrication Orders", Path: "/browse?availability=all&type=lo"},
				{Label: "MWO - Modification Work Orders", Path: "/browse?availability=all&type=mwo"},
				{Label: "SB - Supply Bulletins", Path: "/browse?availability=all&type=sb"},
				{Label: "SC - Supply Catalogs", Path: "/browse?availability=all&type=sc"},
				{Label: "TB - Technical Bulletins", Path: "/browse?availability=all&type=tb"},
				{Label: "TM - Technical Manuals", Path: "/browse?availability=all&type=tm"},
			}},
			{Label: "Training and Doctrine", Items: []NavigationItem{
				{Label: "ADP - Army Doctrine Publications", Path: "/browse?availability=all&type=adp"},
				{Label: "ADRP - Army Doctrine References Publications", Path: "/browse?availability=all&type=adrp"},
				{Label: "ATP - Army Techniques Publications", Path: "/browse?availability=all&type=atp"},
				{Label: "ATTP - Army Tactics, Techniques, and Procedures", Path: "/browse?availability=all&type=attp"},
				{Label: "CTA - Common Tables of Allowance", Path: "/browse?availability=all&type=cta"},
				{Label: "FM - Field Manuals", Path: "/browse?availability=all&type=fm"},
				{Label: "GTA - Graphic Training Aides", Path: "/browse?availability=all&type=gta"},
				{Label: "JTA - Joint Tables of Allowance", Path: "/browse?availability=all&type=jta"},
				{Label: "STP - Soldier Training Publications", Path: "/browse?availability=all&type=stp"},
				{Label: "TC - Training Circulars", Path: "/browse?availability=all&type=tc"},
			}},
			{Label: "Engineering", Items: []NavigationItem{
				{Label: "TM - Technical Manuals", Path: "/browse?availability=all&collection=engineering&type=tm"},
				{Label: "TB - Technical Bulletins", Path: "/browse?availability=all&collection=engineering&type=tb"},
			}},
			{Label: "Medical", Items: []NavigationItem{
				{Label: "TM - Technical Manuals", Path: "/browse?availability=all&collection=medical&type=tm"},
				{Label: "TB - Technical Bulletins", Path: "/browse?availability=all&collection=medical&type=tb"},
				{Label: "SB - Supply Bulletins", Path: "/browse?availability=all&collection=medical&type=sb"},
				{Label: "SC - Supply Catalogs", Path: "/browse?availability=all&collection=medical&type=sc"},
				{Label: "Miscellaneous", Heading: true},
				{Label: "MCM - Manuals for Courts-Martial", Path: "/browse?availability=all&type=mcm"},
			}},
		},
	},
	{Label: "Strategic Documents", Path: "/browse?availability=all&type=sd"},
	{Label: "Resources", Path: "/resources/guidance", Children: []NavigationItem{{Label: "Principal Officials' Guidance", Path: "/resources/guidance"}}},
	// {Label: "Resources", Path: "/resources", Groups: []NavigationGroup{
	// 	{Label: "APD Reports & News", Items: []NavigationItem{
	// 		{Label: "All resources", Path: "/resources"},
	// 		{Label: "New publications", Path: "/resources/releases"},
	// 		{Label: "New forms", Path: "/forms?category=latest"},
	// 		{Label: "ABCA directory", Path: "/resources/abca"},
	// 	}},
	// 	{Label: "APD Publishing Guidance", Items: []NavigationItem{
	// 		{Label: "Principal Officials' Guidance", Path: "/resources/guidance"},
	// 		{Label: "Publishing resources (CAC resources)", Path: "/resources/publishing"},
	// 		{Label: "Form resources (CAC resources)", Path: "/resources/forms_management"},
	// 	}},
	// 	{Label: "FAQs", Items: []NavigationItem{
	// 		{Label: "Frequently Asked Questions", Path: "/resources/faq"},
	// 	}},
	// 	{Label: "External Links", Items: []NavigationItem{
	// 		{Label: "Publishing links", Path: "/resources/links"},
	// 		{Label: "Contact Us", Path: "/resources/contact"},
	// 	}},
	// 	{Label: "Printing & Ordering", Items: []NavigationItem{
	// 		{Label: "Printing and ordering information", Path: "/resources/printing"},
	// 		{Label: "Printing Services", Path: "https://cecom.army.mil/USAISEC/Apmdc"},
	// 		{Label: "Ordering Services", Path: "https://www.orderportal.army.mil"},
	// 	}},
	// }},
}

// PrimaryNavigation returns the canonical top-level destinations in display order.
// When catalogNavigation is false, Forms and Publications are omitted.
func PrimaryNavigation(catalogNavigation bool) []NavigationItem {
	items := make([]NavigationItem, 0, len(primaryNavigation))
	for _, item := range primaryNavigation {
		if !catalogNavigation && (item.Label == "Forms" || item.Label == "Publications") {
			continue
		}
		item.Children = append([]NavigationItem(nil), item.Children...)
		if len(item.Groups) > 0 {
			groups := make([]NavigationGroup, len(item.Groups))
			for groupIndex, group := range item.Groups {
				groups[groupIndex] = group
				groups[groupIndex].Items = append([]NavigationItem(nil), group.Items...)
			}
			item.Groups = groups
		}
		items = append(items, item)
	}
	return items
}
