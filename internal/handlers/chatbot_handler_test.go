package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// mockGeminiService is a mock implementation of GeminiService for testing
type mockGeminiService struct {
	processFunc func(message string, sessionID string) (string, string, error)
}

func (m *mockGeminiService) ProcessChatMessage(message string, sessionID string) (string, string, error) {
	if m.processFunc != nil {
		return m.processFunc(message, sessionID)
	}
	return "mock response", "mock-session-id", nil
}

func (m *mockGeminiService) RegisterFunctionHandlers(handlers map[string]services.FunctionHandler) {
	// Mock implementation
}

func (m *mockGeminiService) Close() error {
	return nil
}

// TestChatHandler_ValidRequest tests successful chat request
func TestChatHandler_ValidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock service
	mockService := &mockGeminiService{
		processFunc: func(message string, sessionID string) (string, string, error) {
			return "Hello! How can I help you?", "session-123", nil
		},
	}

	// Create handler
	handler := NewChatbotHandler(mockService)

	// Create test request
	reqBody := models.ChatRequest{
		Message:   "Hello",
		SessionID: "",
	}
	jsonBody, _ := json.Marshal(reqBody)

	// Create HTTP request
	req, _ := http.NewRequest(http.MethodPost, "/api/chat", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call handler
	handler.Chat(c)

	// Assert response
	assert.Equal(t, http.StatusOK, w.Code)

	var response models.ChatResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Hello! How can I help you?", response.Message)
	assert.Equal(t, "session-123", response.SessionID)
}

// TestChatHandler_WithSessionID tests chat request with existing session ID
func TestChatHandler_WithSessionID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock service that verifies session ID is passed
	mockService := &mockGeminiService{
		processFunc: func(message string, sessionID string) (string, string, error) {
			assert.Equal(t, "existing-session", sessionID)
			return "Response for existing session", sessionID, nil
		},
	}

	// Create handler
	handler := NewChatbotHandler(mockService)

	// Create test request with session ID
	reqBody := models.ChatRequest{
		Message:   "Continue conversation",
		SessionID: "existing-session",
	}
	jsonBody, _ := json.Marshal(reqBody)

	// Create HTTP request
	req, _ := http.NewRequest(http.MethodPost, "/api/chat", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call handler
	handler.Chat(c)

	// Assert response
	assert.Equal(t, http.StatusOK, w.Code)

	var response models.ChatResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Response for existing session", response.Message)
	assert.Equal(t, "existing-session", response.SessionID)
}

// TestChatHandler_MissingMessage tests error when message is missing
func TestChatHandler_MissingMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock service
	mockService := &mockGeminiService{}

	// Create handler
	handler := NewChatbotHandler(mockService)

	// Create test request without message
	reqBody := models.ChatRequest{
		Message:   "",
		SessionID: "",
	}
	jsonBody, _ := json.Marshal(reqBody)

	// Create HTTP request
	req, _ := http.NewRequest(http.MethodPost, "/api/chat", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call handler
	handler.Chat(c)

	// Assert response
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response.Error, "Invalid request")
}

// TestChatHandler_InvalidJSON tests error when JSON is malformed
func TestChatHandler_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock service
	mockService := &mockGeminiService{}

	// Create handler
	handler := NewChatbotHandler(mockService)

	// Create HTTP request with invalid JSON
	req, _ := http.NewRequest(http.MethodPost, "/api/chat", bytes.NewBufferString("{invalid json"))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call handler
	handler.Chat(c)

	// Assert response
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response.Error, "Invalid request")
}

// TestChatHandler_GeminiUnavailable tests error when Gemini service is unavailable
func TestChatHandler_GeminiUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock service that returns unavailable error
	mockService := &mockGeminiService{
		processFunc: func(message string, sessionID string) (string, string, error) {
			return "", "", services.ErrGeminiUnavailable
		},
	}

	// Create handler
	handler := NewChatbotHandler(mockService)

	// Create test request
	reqBody := models.ChatRequest{
		Message:   "Hello",
		SessionID: "",
	}
	jsonBody, _ := json.Marshal(reqBody)

	// Create HTTP request
	req, _ := http.NewRequest(http.MethodPost, "/api/chat", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call handler
	handler.Chat(c)

	// Assert response
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)

	var response models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response.Error, "Gemini AI service is unavailable")
}

// TestChatHandler_ProcessingError tests error during message processing
func TestChatHandler_ProcessingError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock service that returns a processing error
	mockService := &mockGeminiService{
		processFunc: func(message string, sessionID string) (string, string, error) {
			return "", "", &testError{msg: "processing failed"}
		},
	}

	// Create handler
	handler := NewChatbotHandler(mockService)

	// Create test request
	reqBody := models.ChatRequest{
		Message:   "Hello",
		SessionID: "",
	}
	jsonBody, _ := json.Marshal(reqBody)

	// Create HTTP request
	req, _ := http.NewRequest(http.MethodPost, "/api/chat", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call handler
	handler.Chat(c)

	// Assert response
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response.Error, "Failed to process chat message")
}

// testError is a simple error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
