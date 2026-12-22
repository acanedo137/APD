package web

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

const requestIDHeader = "X-Request-ID"

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{8,128}$`)

type responseMetrics struct {
	http.ResponseWriter

	status int
	bytes  int
}

// WriteHeader records the first response status before forwarding it to the wrapped writer.
func (metrics *responseMetrics) WriteHeader(status int) {
	if metrics.status != 0 {
		return
	}

	metrics.status = status
	metrics.ResponseWriter.WriteHeader(status)
}

// Write records the response size while forwarding data to the wrapped writer.
func (metrics *responseMetrics) Write(data []byte) (int, error) {
	if metrics.status == 0 {
		metrics.WriteHeader(http.StatusOK)
	}

	written, err := metrics.ResponseWriter.Write(data)
	metrics.bytes += written

	return written, err
}

// Unwrap allows http.ResponseController to reach the original writer.
func (metrics *responseMetrics) Unwrap() http.ResponseWriter {
	return metrics.ResponseWriter
}

// middleware composes the application's HTTP middleware in request execution order.
func (app *App) middleware(next http.Handler) http.Handler {
	next = app.accessLogMiddleware(next)
	next = app.cachePolicyMiddleware(next)
	next = app.securityHeadersMiddleware(next)
	next = app.recoveryMiddleware(next)
	next = app.catalogNavigationContextMiddleware(next)
	next = app.gtmContextMiddleware(next)
	next = requestIDMiddleware(next)

	return next
}

// catalogNavigationContextMiddleware makes the configured navigation mode available to shared templates.
func (app *App) catalogNavigationContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		ctx := requestcontext.WithCatalogNavigation(request.Context(), app.catalogNavigation)
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

// gtmContextMiddleware makes configured analytics available to shared page templates.
func (app *App) gtmContextMiddleware(next http.Handler) http.Handler {
	if app.gtmContainerID == "" {
		return next
	}

	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		ctx := requestcontext.WithGTMContainerID(request.Context(), app.gtmContainerID)
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

// requestIDMiddleware validates or generates a request ID and adds it to the request context.
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		requestID, err := newRequestID()
		if err != nil {
			http.Error(
				writer,
				"Internal Server Error",
				http.StatusInternalServerError,
			)
			return
		}

		writer.Header().Set(requestIDHeader, requestID)
		ctx := requestcontext.WithRequestID(
			request.Context(),
			requestID,
		)

		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

// recoveryMiddleware converts handler panics into logged internal-server-error responses.
func (app *App) recoveryMiddleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			app.logger.ErrorContext(
				request.Context(),
				"audit event",
				"event_type", "http.request",
				"action", "process",
				"outcome", "failure",
				"request_id",
				requestcontext.RequestID(request.Context()),
				"method",
				request.Method,
				"route",
				routePattern(request),
				"error_type",
				fmt.Sprintf("%T", recovered),
			)

			common.RenderResponse(writer, request, app.logger, common.ErrorPage(
				"Server error | Army Publishing Directorate",
				"We could not complete your request",
				"ArmyPubs is temporarily unable to complete this request. Please try again later.",
			), common.RenderOptions{Status: http.StatusInternalServerError, Renderer: "common.ErrorPage"})
		}()

		next.ServeHTTP(writer, request)
	})
}

// securityHeadersMiddleware adds restrictive browser security headers to every response.
func (app *App) securityHeadersMiddleware(
	next http.Handler,
) http.Handler {
	contentSecurityPolicy := app.contentSecurityPolicy()

	return http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		headers := writer.Header()

		headers.Set("Content-Security-Policy", contentSecurityPolicy)
		headers.Set("Referrer-Policy", "no-referrer")
		headers.Set("X-Content-Type-Options", "nosniff")
		headers.Set("X-Frame-Options", "DENY")
		headers.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		headers.Set("Cross-Origin-Opener-Policy", "same-origin")
		headers.Set("Cross-Origin-Resource-Policy", "same-origin")
		headers.Set("X-Permitted-Cross-Domain-Policies", "none")
		headers.Set(
			"Permissions-Policy",
			"camera=(), geolocation=(), microphone=()",
		)

		next.ServeHTTP(writer, request)
	})
}

// contentSecurityPolicy builds the response CSP header. `worker-src 'self'`
// allows the vendored same-origin pdf.js worker module without widening script
// or framing origins.
func (app *App) contentSecurityPolicy() string {
	policy := "default-src 'self'; " +
		"base-uri 'self'; " +
		"form-action 'self'; " +
		"frame-ancestors 'none'; " +
		"object-src 'none'; " +
		"worker-src 'self'"
	if app.gtmContainerID == "" {
		return policy
	}

	return policy + "; " +
		"script-src 'self' https://www.googletagmanager.com; " +
		"connect-src 'self' https://*.analytics.google.com https://*.google-analytics.com https://*.googletagmanager.com; " +
		"img-src 'self' https://*.google-analytics.com https://*.googletagmanager.com"
}

// cachePolicyMiddleware assigns cache policies for static assets and dynamic responses.
func (app *App) cachePolicyMiddleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		if isStaticPath(request.URL.Path) && !app.disableCache {
			writer.Header().Set(
				"Cache-Control",
				"public, max-age=3600",
			)
		} else {
			writer.Header().Set("Cache-Control", "no-store")
		}

		next.ServeHTTP(writer, request)
	})
}

// accessLogMiddleware records response metrics and structured request completion details.
func (app *App) accessLogMiddleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		started := time.Now()

		metrics := &responseMetrics{
			ResponseWriter: writer,
		}

		next.ServeHTTP(metrics, request)

		status := metrics.status
		if status == 0 {
			status = http.StatusOK
		}

		app.logger.InfoContext(
			request.Context(),
			"audit event",
			"event_type", "http.request",
			"action", "complete",
			"outcome", requestOutcome(status),
			"request_id",
			requestcontext.RequestID(request.Context()),
			"method",
			request.Method,
			"route",
			routePattern(request),
			"status",
			status,
			"bytes",
			metrics.bytes,
			"duration_ms",
			time.Since(started).Milliseconds(),
			"external_request_id",
			sanitizedExternalRequestID(request.Header.Get(requestIDHeader)),
		)
	})
}

func requestOutcome(status int) string {
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return "denied"
	}
	if status >= http.StatusInternalServerError {
		return "failure"
	}
	if status >= http.StatusBadRequest {
		return "rejected"
	}
	return "success"
}

func routePattern(request *http.Request) string {
	if pattern := request.Pattern; pattern != "" {
		return pattern
	}
	return "unmatched"
}

func sanitizedExternalRequestID(value string) string {
	if !validRequestID.MatchString(value) {
		return ""
	}
	return value
}

// newRequestID generates a cryptographically random hexadecimal request identifier.
func newRequestID() (string, error) {
	var value [16]byte

	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate request ID: %w", err)
	}

	return hex.EncodeToString(value[:]), nil
}

// isStaticPath reports whether a URL path addresses an embedded static asset.
func isStaticPath(path string) bool {
	const staticPrefix = "/static/"

	return len(path) >= len(staticPrefix) &&
		path[:len(staticPrefix)] == staticPrefix
}
