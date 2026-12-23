package legacyredirect

import "net/http"

const (
	detailsPath        = "/productmaps/pubform/details.aspx"
	detailsPrinterPath = "/productmaps/pubform/details_printer.aspx"
	contentSearchPath  = "/productmaps/pubform/contentsearch.aspx"
	crrdPubPath        = "/search/crrdpub.aspx"
	igPubPath          = "/search/igpub.aspx"
)

var dynamicPaths = [...]string{detailsPath, detailsPrinterPath, contentSearchPath, crrdPubPath, igPubPath}

// Route describes one static legacy path and its canonical destination.
type Route struct {
	Path   string
	Target string
	Status int
	Reason string
}

func permanent(path, target string) Route {
	return Route{Path: path, Target: target, Status: http.StatusPermanentRedirect}
}

func temporary(path, target string) Route {
	return Route{Path: path, Target: target, Status: http.StatusTemporaryRedirect}
}

func unimplemented(path, reason string) Route {
	return Route{Path: path, Reason: reason}
}
