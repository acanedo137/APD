// Package common provides shared page components and HTTP response helpers for
// feature packages.
//
// It owns presentation conventions that must remain consistent across routes,
// including page chrome, pagination, HTMX full-page versus fragment rendering,
// and error responses. Feature packages keep their route-specific templates and
// view models locally rather than turning common into a general UI framework.
package common
