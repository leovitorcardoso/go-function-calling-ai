package handlers

import (
	"net/http"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/gin-gonic/gin"
)

// ChatbotHandler handles chatbot-related HTTP requests
type ChatbotHandler struct {
	geminiService services.GeminiServiceInterface
}

// NewChatbotHandler creates a new ChatbotHandler
func NewChatbotHandler(geminiService services.GeminiServiceInterface) *ChatbotHandler {
	return &ChatbotHandler{
		geminiService: geminiService,
	}
}

// Chat handles POST /api/chat requests
func (h *ChatbotHandler) Chat(c *gin.Context) {
	var req models.ChatRequest

	// Validate and bind JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Details: []string{err.Error()},
		})
		return
	}

	// Process chat message
	response, sessionID, err := h.geminiService.ProcessChatMessage(req.Message, req.SessionID)
	if err != nil {
		// Check if it's a rate limit error
		if err == services.ErrRateLimitExceeded {
			c.JSON(http.StatusTooManyRequests, models.ErrorResponse{
				Error:   "Rate limit exceeded",
				Details: []string{"Too many requests. Please try again in a moment."},
			})
			return
		}

		// Check if it's a Gemini unavailable error
		if err == services.ErrGeminiUnavailable {
			c.JSON(http.StatusServiceUnavailable, models.ErrorResponse{
				Error:   "Gemini AI service is unavailable",
				Details: []string{"Please ensure GEMINI_API_KEY is configured"},
			})
			return
		}

		// Other errors
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to process chat message",
			Details: []string{err.Error()},
		})
		return
	}

	// Return successful response
	c.JSON(http.StatusOK, models.ChatResponse{
		Message:   response,
		SessionID: sessionID,
	})
}
