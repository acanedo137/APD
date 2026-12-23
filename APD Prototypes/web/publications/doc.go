// Package publications serves structured publication listing and record-detail
// views over HTTP.
//
// It owns collection and record routes, request-to-filter mapping, and
// presentation models for metadata. The viewer subpackage owns extracted
// document rendering and stable logical-node links; keeping it separate avoids
// coupling catalog pages to the viewer behavior.
package publications
