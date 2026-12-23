package agent

import (
	"errors"
	"net/http"
	"strings"

	domainagent "code.cdso.army.mil/ai2c/armypubs/app/internal/agent"
	"code.cdso.army.mil/ai2c/armypubs/app/web/common"
	"code.cdso.army.mil/ai2c/armypubs/app/web/requestcontext"
)

const (
	agentPageTitle      = "Ask Agent | Army Publishing Directorate"
	maxFormRequestBytes = 64 << 10
)

// PageView contains the presentation state for the /agent page.
type PageView struct {
	PageTitle    string // PageTitle is the browser page title.
	Question     string // Question is the user's submitted question text.
	Answer       string // Answer is the grounded plain-text response returned by the agent.
	Configured   bool   // Configured reports whether an agent service is available.
	Answered     bool   // Answered reports whether an answer is available to display.
	ErrorMessage string // ErrorMessage is the safe user-facing error text.
}

func (h *handler) show(writer http.ResponseWriter, request *http.Request) {
	common.RenderResponse(writer, request, h.logger, Page(PageView{
		PageTitle:  agentPageTitle,
		Configured: h.service != nil,
	}), common.RenderOptions{
		Status:   http.StatusOK,
		Renderer: "agent.Page",
	})
}

func (h *handler) ask(writer http.ResponseWriter, request *http.Request) {
	view := PageView{
		PageTitle:  agentPageTitle,
		Configured: h.service != nil,
	}
	if h.service == nil {
		common.RenderResponse(writer, request, h.logger, Page(view), common.RenderOptions{
			Status:   http.StatusServiceUnavailable,
			Renderer: "agent.Page",
		})
		return
	}

	request.Body = http.MaxBytesReader(writer, request.Body, maxFormRequestBytes)
	if err := request.ParseForm(); err != nil {
		view.ErrorMessage = "Unable to read your question. Please submit a shorter question."
		common.RenderResponse(writer, request, h.logger, Page(view), common.RenderOptions{
			Status:   http.StatusBadRequest,
			Renderer: "agent.Page",
		})
		return
	}

	question := strings.TrimSpace(request.PostForm.Get("question"))
	view.Question = question

	answer, err := h.service.Ask(request.Context(), question)
	if err != nil {
		status := http.StatusBadGateway
		view.ErrorMessage = "The agent is temporarily unavailable. Please try again later."
		switch {
		case errors.Is(err, domainagent.ErrEmptyQuery):
			status = http.StatusBadRequest
			view.ErrorMessage = "Please enter a question to ask the agent."
		case errors.Is(err, domainagent.ErrQueryTooLong):
			status = http.StatusBadRequest
			view.ErrorMessage = "Question is too long (maximum 4,000 characters)."
		case errors.Is(err, domainagent.ErrInvalidQuery):
			status = http.StatusBadRequest
			view.ErrorMessage = "Invalid question."
		case errors.Is(err, domainagent.ErrTimeout):
			status = http.StatusGatewayTimeout
			view.ErrorMessage = "The agent took too long to respond. Please try again or shorten your question."
			h.logger.ErrorContext(
				request.Context(),
				"agent request timed out",
				"request_id", requestcontext.RequestID(request.Context()),
				"error", err,
			)
		default:
			h.logger.ErrorContext(
				request.Context(),
				"agent request failed",
				"request_id", requestcontext.RequestID(request.Context()),
				"error", err,
			)
		}
		common.RenderResponse(writer, request, h.logger, Page(view), common.RenderOptions{
			Status:   status,
			Renderer: "agent.Page",
		})
		return
	}

	view.Answer = answer
	view.Answered = true
	common.RenderResponse(writer, request, h.logger, Page(view), common.RenderOptions{
		Status:   http.StatusOK,
		Renderer: "agent.Page",
	})
}
