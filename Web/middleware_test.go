package web

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

func TestRequestIDMiddlewareGeneratesRequestID(t *testing.T) {
	var contextRequestID string

	next := http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		contextRequestID = requestcontext.RequestID(request.Context())
		writer.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	requestIDMiddleware(next).ServeHTTP(response, request)

	responseRequestID := response.Header().Get(requestIDHeader)

	if !validRequestID.MatchString(responseRequestID) {
		t.Fatalf(
			"generated request ID %q is invalid",
			responseRequestID,
		)
	}

	if contextRequestID != responseRequestID {
		t.Errorf(
			"context request ID = %q, response request ID = %q",
			contextRequestID,
			responseRequestID,
		)
	}
}

func TestRequestIDMiddlewareGeneratesCanonicalIDAndPreservesExternalIDForLogs(t *testing.T) {
	const externalRequestID = "request-12345678"

	var contextRequestID string
	next := http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		contextRequestID = requestcontext.RequestID(request.Context())
		writer.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, externalRequestID)

	response := httptest.NewRecorder()
	requestIDMiddleware(next).ServeHTTP(response, request)

	if got := response.Header().Get(requestIDHeader); got == externalRequestID {
		t.Error("client request ID was used as the canonical request ID")
	}
	if contextRequestID != response.Header().Get(requestIDHeader) {
		t.Errorf("context request ID = %q, want response request ID %q", contextRequestID, response.Header().Get(requestIDHeader))
	}
}

func TestRequestIDMiddlewareReplacesInvalidRequestID(t *testing.T) {
	const malformedRequestID = "<script>alert(1)</script>"

	next := http.HandlerFunc(func(
		writer http.ResponseWriter,
		_ *http.Request,
	) {
		writer.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, malformedRequestID)

	response := httptest.NewRecorder()
	requestIDMiddleware(next).ServeHTTP(response, request)

	got := response.Header().Get(requestIDHeader)

	if got == malformedRequestID {
		t.Fatal("malformed request ID was reflected")
	}

	if !validRequestID.MatchString(got) {
		t.Errorf("replacement request ID %q is invalid", got)
	}
}

func TestGTMContextMiddleware(t *testing.T) {
	const containerID = "GTM-TEST1234"

	var got string
	next := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		got = requestcontext.GTMContainerID(request.Context())
		writer.WriteHeader(http.StatusNoContent)
	})

	app := &App{gtmContainerID: containerID}
	app.gtmContextMiddleware(next).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/", nil),
	)

	if got != containerID {
		t.Errorf("GTM container ID = %q, want %q", got, containerID)
	}
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(
		writer http.ResponseWriter,
		_ *http.Request,
	) {
		writer.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	app := &App{}
	app.securityHeadersMiddleware(next).ServeHTTP(response, request)

	assertHeader(
		t,
		response,
		"X-Content-Type-Options",
		"nosniff",
	)
	assertHeader(t, response, "X-Frame-Options", "DENY")
	assertHeader(t, response, "Referrer-Policy", "no-referrer")
	assertHeader(t, response, "Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
	assertHeader(t, response, "Cross-Origin-Opener-Policy", "same-origin")
	assertHeader(t, response, "Cross-Origin-Resource-Policy", "same-origin")
	assertHeader(t, response, "X-Permitted-Cross-Domain-Policies", "none")

	csp := response.Header().Get("Content-Security-Policy")
	wantCSP := "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'; object-src 'none'; worker-src 'self'"
	if csp != wantCSP {
		t.Errorf("CSP = %q, want %q", csp, wantCSP)
	}
}

func TestSecurityHeadersMiddlewareAllowsConfiguredGoogleTagManager(t *testing.T) {
	next := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})
	app := &App{gtmContainerID: "GTM-TEST1234"}
	response := httptest.NewRecorder()

	app.securityHeadersMiddleware(next).ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/", nil),
	)

	csp := response.Header().Get("Content-Security-Policy")
	for _, want := range []string{
		"script-src 'self' https://www.googletagmanager.com",
		"connect-src 'self' https://*.analytics.google.com https://*.google-analytics.com https://*.googletagmanager.com",
		"img-src 'self' https://*.google-analytics.com https://*.googletagmanager.com",
		"worker-src 'self'",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP = %q, want directive %q", csp, want)
		}
	}
	if strings.Contains(csp, "'unsafe-inline'") {
		t.Errorf("CSP = %q, must not allow inline scripts", csp)
	}
}

func TestCachePolicyMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(
		writer http.ResponseWriter,
		_ *http.Request,
	) {
		writer.WriteHeader(http.StatusNoContent)
	})

	tests := []struct {
		name         string
		path         string
		disableCache bool
		wantPolicy   string
	}{
		{
			name:       "dynamic page",
			path:       "/publications",
			wantPolicy: "no-store",
		},
		{
			name:       "health endpoint",
			path:       "/healthz",
			wantPolicy: "no-store",
		},
		{
			name:       "static asset",
			path:       "/static/css/site.css",
			wantPolicy: "public, max-age=3600",
		},
		{
			name:         "static asset during development",
			path:         "/static/css/site.css",
			disableCache: true,
			wantPolicy:   "no-store",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := &App{disableCache: test.disableCache}

			request := httptest.NewRequest(
				http.MethodGet,
				test.path,
				nil,
			)
			response := httptest.NewRecorder()

			app.cachePolicyMiddleware(next).ServeHTTP(
				response,
				request,
			)

			assertHeader(
				t,
				response,
				"Cache-Control",
				test.wantPolicy,
			)
		})
	}
}

func TestRecoveryMiddlewareReturnsServerError(t *testing.T) {
	var logOutput bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logOutput, nil))
	app := &App{
		logger: logger,
	}

	next := http.HandlerFunc(func(
		http.ResponseWriter,
		*http.Request,
	) {
		panic("test panic")
	})

	handler := requestIDMiddleware(
		app.recoveryMiddleware(next),
	)

	request := httptest.NewRequest(http.MethodGet, "/panic", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf(
			"status = %d, want %d",
			response.Code,
			http.StatusInternalServerError,
		)
	}

	if strings.Contains(response.Body.String(), "test panic") {
		t.Error("panic details were exposed in the response")
	}

	for _, want := range []string{
		"<!doctype html>",
		"We could not complete your request",
		"Army Publishing Directorate",
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("server-error response does not contain %q", want)
		}
	}

	if !strings.Contains(logOutput.String(), "http.request") {
		t.Error("panic audit event was not recorded in application logs")
	}
	if strings.Contains(logOutput.String(), "test panic") {
		t.Error("panic value was included in application logs")
	}
}

func TestAccessLogRecordsSafeRequestMetadata(t *testing.T) {
	var logOutput bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logOutput, nil))
	app := &App{
		logger: logger,
	}

	next := http.HandlerFunc(func(
		writer http.ResponseWriter,
		_ *http.Request,
	) {
		writer.WriteHeader(http.StatusCreated)

		_, _ = writer.Write([]byte("created"))
	})

	handler := requestIDMiddleware(
		app.accessLogMiddleware(next),
	)

	request := httptest.NewRequest(
		http.MethodGet,
		"/publications?secret=do-not-log",
		nil,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	var record map[string]any
	if err := json.Unmarshal(logOutput.Bytes(), &record); err != nil {
		t.Fatalf("decode access log: %v", err)
	}

	if record["route"] != "unmatched" {
		t.Errorf(
			"log route = %v, want %q",
			record["route"],
			"unmatched",
		)
	}

	if record["status"] != float64(http.StatusCreated) {
		t.Errorf(
			"log status = %v, want %d",
			record["status"],
			http.StatusCreated,
		)
	}

	for _, sensitive := range []string{"do-not-log", "/publications"} {
		if strings.Contains(logOutput.String(), sensitive) {
			t.Errorf("raw request value %q was included in access log", sensitive)
		}
	}

	if record["request_id"] == "" {
		t.Error("access log does not contain a request ID")
	}
	if record["event_type"] != "http.request" {
		t.Errorf("event type = %v, want %q", record["event_type"], "http.request")
	}
	if record["action"] != "complete" {
		t.Errorf("action = %v, want %q", record["action"], "complete")
	}
	if record["outcome"] != "success" {
		t.Errorf("outcome = %v, want %q", record["outcome"], "success")
	}
	if record["external_request_id"] != "" {
		t.Errorf("external request ID = %v, want empty for missing header", record["external_request_id"])
	}
}

func TestAccessLogUsesRoutePattern(t *testing.T) {
	var logOutput bytes.Buffer
	app := &App{logger: slog.New(slog.NewJSONHandler(&logOutput, nil))}
	mux := http.NewServeMux()
	mux.Handle("GET /forms/{formID}", app.accessLogMiddleware(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})))

	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/forms/da-form-4856", nil))

	var record map[string]any
	if err := json.Unmarshal(logOutput.Bytes(), &record); err != nil {
		t.Fatalf("decode access log: %v", err)
	}
	if record["route"] != "GET /forms/{formID}" {
		t.Errorf("route = %v, want %q", record["route"], "GET /forms/{formID}")
	}
	if strings.Contains(logOutput.String(), "da-form-4856") {
		t.Error("route event included raw form ID")
	}
}

func TestRequestOutcome(t *testing.T) {
	tests := []struct {
		status int
		want   string
	}{
		{status: http.StatusOK, want: "success"},
		{status: http.StatusUnauthorized, want: "denied"},
		{status: http.StatusForbidden, want: "denied"},
		{status: http.StatusBadRequest, want: "rejected"},
		{status: http.StatusTooManyRequests, want: "rejected"},
		{status: http.StatusInternalServerError, want: "failure"},
	}
	for _, test := range tests {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			if got := requestOutcome(test.status); got != test.want {
				t.Errorf("requestOutcome(%d) = %q, want %q", test.status, got, test.want)
			}
		})
	}
}

func TestAccessLogRecordsSanitizedExternalRequestID(t *testing.T) {
	var logOutput bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logOutput, nil))
	app := &App{logger: logger}

	handler := requestIDMiddleware(app.accessLogMiddleware(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, "external-12345678")
	handler.ServeHTTP(httptest.NewRecorder(), request)

	var record map[string]any
	if err := json.Unmarshal(logOutput.Bytes(), &record); err != nil {
		t.Fatalf("decode access log: %v", err)
	}
	if record["external_request_id"] != "external-12345678" {
		t.Errorf("external request ID = %v, want %q", record["external_request_id"], "external-12345678")
	}
}

func TestResponseMetricsRecordsImplicitSuccess(t *testing.T) {
	response := httptest.NewRecorder()
	metrics := &responseMetrics{
		ResponseWriter: response,
	}

	_, err := metrics.Write([]byte("hello"))
	if err != nil {
		t.Fatalf("Write() returned an error: %v", err)
	}

	if metrics.status != http.StatusOK {
		t.Errorf(
			"status = %d, want %d",
			metrics.status,
			http.StatusOK,
		)
	}

	if metrics.bytes != 5 {
		t.Errorf("bytes = %d, want 5", metrics.bytes)
	}
}

func TestRequestIDFromMissingContextIsEmpty(t *testing.T) {
	if got := requestcontext.RequestID(context.Background()); got != "" {
		t.Errorf("request ID = %q, want empty string", got)
	}
}

func assertHeader(
	t *testing.T,
	response *httptest.ResponseRecorder,
	name string,
	want string,
) {
	t.Helper()

	if got := response.Header().Get(name); got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}
