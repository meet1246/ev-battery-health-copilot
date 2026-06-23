package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/agent"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// maxQuestionLength bounds the user's question length.
const maxQuestionLength = 500

// AskHandler answers a follow-up question about the latest analysis. It requires
// a prior successful /api/analyze in this session (stored in analysisContext).
func AskHandler(ag *agent.Agent, store *analysisContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				`Invalid request body. Send JSON like {"question": "..."}.`,
			))
			return
		}

		question := strings.TrimSpace(req.Question)
		if question == "" {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("Question cannot be empty."))
			return
		}
		if len(question) > maxQuestionLength {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				fmt.Sprintf("Question must be %d characters or fewer.", maxQuestionLength),
			))
			return
		}

		analysis, factors, report, ok := store.snapshot()
		if !ok {
			c.JSON(http.StatusOK, models.NewErrorResponse(
				"No battery analysis available. Upload and analyze a CSV file before asking questions.",
			))
			return
		}

		answer, source := ag.AnswerQuestion(c.Request.Context(), question, analysis, factors, report)
		c.JSON(http.StatusOK, models.AskResponse{
			Success:     true,
			Answer:      answer,
			AgentSource: source,
		})
	}
}
