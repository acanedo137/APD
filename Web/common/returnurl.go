package common

import "net/url"

// BrowseReturnURL returns value when it is a relative Browse URL.
func BrowseReturnURL(value string) string {
	parsed, err := url.Parse(value)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || parsed.Path != "/browse" {
		return ""
	}
	return parsed.RequestURI()
}
