package navigation

import "net/url"

// FormPath returns the canonical detail path for a form identifier.
func FormPath(id string) string {
	return "/forms/" + url.PathEscape(id)
}

// FormDownloadPath returns the product download path for a form.
func FormDownloadPath(id, format, productID string) string {
	values := url.Values{}
	if productID != "" {
		values.Set("product", productID)
	}
	path := FormPath(id) + "/download/" + url.PathEscape(format)
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return path
}
