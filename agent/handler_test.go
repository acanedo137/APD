package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	domainagent "code.cdso.army.mil/ai2c/armypubs/app/internal/agent"
)

type answererStub struct {
	answer string
	err    error
}

func (s answererStub) Answer(context.Context, string) (string, error) {
	return s.answer, s.err
}

func newTestAgentMux(svc *domainagent.Service) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), svc)
	return mux
}

func postQuestionRequest(question string) *http.Request {
	form := url.Values{"question": {question}}
	req := httptest.NewRequest(http.MethodPost, "/agent", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

func TestAgentGetUnconfiguredAndConfigured(t *testing.T) {
	t.Run("unconfigured renders notice", func(t *testing.T) {
		mux := newTestAgentMux(nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/agent", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "not configured in this environment") {
			t.Error("body missing unconfigured notice")
		}
		if strings.Contains(body, `data-agent-form`) {
			t.Error("form rendered when agent is unconfigured")
		}
	})

	t.Run("configured renders form", func(t *testing.T) {
		svc := domainagent.NewService(answererStub{answer: "ok"})
		mux := newTestAgentMux(svc)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/agent", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`Ask ArmyPubs Agent`,
			`method="post"`,
			`action="/agent"`,
			`name="question"`,
			`/static/js/agent-form.js`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("body missing %q", want)
			}
		}
	})
}

func TestAgentPostUnconfiguredReturnsServiceUnavailable(t *testing.T) {
	mux := newTestAgentMux(nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, postQuestionRequest("What is mission command?"))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "not configured in this environment") {
		t.Error("body missing unconfigured notice")
	}
}

func TestAgentPostRendersAnswerAndEscapesHTML(t *testing.T) {
	svc := domainagent.NewService(answererStub{
		answer: "Mission command uses <script>alert(1)</script> disciplined initiative.",
	})
	mux := newTestAgentMux(svc)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, postQuestionRequest("What is <b>mission command</b>?"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"What is &lt;b&gt;mission command&lt;/b&gt;?",
		"Mission command uses &lt;script&gt;alert(1)&lt;/script&gt; disciplined initiative.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing escaped text %q", want)
		}
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Error("answer was not HTML-escaped")
	}
}

func TestAgentPostHandlesValidationAndUpstreamErrors(t *testing.T) {
	tests := []struct {
		name          string
		question      string
		stubErr       error
		wantStatus    int
		wantMessage   string
		forbiddenLeak string
	}{
		{
			name:        "blank question",
			question:    "   ",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Please enter a question to ask the agent.",
		},
		{
			name:        "question too long",
			question:    strings.Repeat("a", domainagent.MaxQueryRunes+1),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Question is too long (maximum 4,000 characters).",
		},
		{
			name:          "upstream invalid query",
			question:      "valid text",
			stubErr:       fmt.Errorf("secret detail: %w", domainagent.ErrInvalidQuery),
			wantStatus:    http.StatusBadRequest,
			wantMessage:   "Invalid question.",
			forbiddenLeak: "secret detail",
		},
		{
			name:          "upstream timeout",
			question:      "What is AR 670-1?",
			stubErr:       fmt.Errorf("foundry deadline: %w", domainagent.ErrTimeout),
			wantStatus:    http.StatusGatewayTimeout,
			wantMessage:   "The agent took too long to respond.",
			forbiddenLeak: "foundry deadline",
		},
		{
			name:          "upstream unavailable",
			question:      "What is AR 670-1?",
			stubErr:       fmt.Errorf("dial tcp 10.0.0.9:8081 refused: %w", domainagent.ErrUnavailable),
			wantStatus:    http.StatusBadGateway,
			wantMessage:   "The agent is temporarily unavailable.",
			forbiddenLeak: "10.0.0.9",
		},
		{
			name:          "unexpected error",
			question:      "What is AR 670-1?",
			stubErr:       errors.New("internal stack detail"),
			wantStatus:    http.StatusBadGateway,
			wantMessage:   "The agent is temporarily unavailable.",
			forbiddenLeak: "internal stack detail",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := domainagent.NewService(answererStub{err: test.stubErr})
			mux := newTestAgentMux(svc)

			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, postQuestionRequest(test.question))

			if rec.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, test.wantStatus)
			}
			body := rec.Body.String()
			if !strings.Contains(body, test.wantMessage) {
				t.Errorf("body missing %q", test.wantMessage)
			}
			if test.forbiddenLeak != "" && strings.Contains(body, test.forbiddenLeak) {
				t.Errorf("internal error %q leaked into HTML response", test.forbiddenLeak)
			}
		})
	}
}
