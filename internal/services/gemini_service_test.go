package services

import (
	"testing"
	"time"

	"github.com/google/generative-ai-go/genai"
	"github.com/stretchr/testify/assert"
)

// TestNewGeminiService_WithoutAPIKey tests that creating a service without API key returns error
func TestNewGeminiService_WithoutAPIKey(t *testing.T) {
	service, err := NewGeminiService("")
	
	assert.Error(t, err)
	assert.Nil(t, service)
	assert.Equal(t, ErrGeminiUnavailable, err)
}

// TestRegisterFunctionHandlers tests function handler registration
func TestRegisterFunctionHandlers(t *testing.T) {
	// Create a minimal GeminiService without actual client
	gs := &GeminiService{
		functionHandlers: make(map[string]FunctionHandler),
	}

	// Create test handlers that return proper map structures
	handler1Called := false
	handler2Called := false

	handlers := map[string]FunctionHandler{
		"test_func1": func(args map[string]interface{}) (interface{}, error) {
			handler1Called = true
			return map[string]interface{}{"result": "result1"}, nil
		},
		"test_func2": func(args map[string]interface{}) (interface{}, error) {
			handler2Called = true
			return map[string]interface{}{"result": "result2"}, nil
		},
	}

	// Register handlers
	gs.RegisterFunctionHandlers(handlers)

	// Verify handlers are registered
	assert.Len(t, gs.functionHandlers, 2)
	assert.Contains(t, gs.functionHandlers, "test_func1")
	assert.Contains(t, gs.functionHandlers, "test_func2")

	// Execute handlers to verify they work
	result1, err1 := gs.executeFunctionCall("test_func1", map[string]interface{}{})
	assert.NoError(t, err1)
	assert.True(t, handler1Called)
	assert.NotNil(t, result1)

	result2, err2 := gs.executeFunctionCall("test_func2", map[string]interface{}{})
	assert.NoError(t, err2)
	assert.True(t, handler2Called)
	assert.NotNil(t, result2)
}

// TestExecuteFunctionCall_FunctionNotFound tests error when function doesn't exist
func TestExecuteFunctionCall_FunctionNotFound(t *testing.T) {
	gs := &GeminiService{
		functionHandlers: make(map[string]FunctionHandler),
	}

	result, err := gs.executeFunctionCall("nonexistent_function", map[string]interface{}{})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrFunctionNotFound)
}

// TestExecuteFunctionCall_Success tests successful function execution
func TestExecuteFunctionCall_Success(t *testing.T) {
	gs := &GeminiService{
		functionHandlers: make(map[string]FunctionHandler),
	}

	// Register a test handler
	expectedResult := map[string]interface{}{
		"status": "success",
		"data":   "test data",
	}

	gs.RegisterFunctionHandlers(map[string]FunctionHandler{
		"test_func": func(args map[string]interface{}) (interface{}, error) {
			return expectedResult, nil
		},
	})

	// Execute function
	result, err := gs.executeFunctionCall("test_func", map[string]interface{}{})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "success", result["status"])
	assert.Equal(t, "test data", result["data"])
}

// TestExecuteFunctionCall_HandlerError tests error handling from function handler
func TestExecuteFunctionCall_HandlerError(t *testing.T) {
	gs := &GeminiService{
		functionHandlers: make(map[string]FunctionHandler),
	}

	// Register a handler that returns an error
	expectedError := &testError{msg: "test error"}

	gs.RegisterFunctionHandlers(map[string]FunctionHandler{
		"error_func": func(args map[string]interface{}) (interface{}, error) {
			return nil, expectedError
		},
	})

	// Execute function
	result, err := gs.executeFunctionCall("error_func", map[string]interface{}{})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedError, err)
}

// TestSessionManager_GetOrCreateSession tests session creation and retrieval
func TestSessionManager_GetOrCreateSession(t *testing.T) {
	sm := NewSessionManager()

	// Create a new session
	session1 := sm.GetOrCreateSession("test-session-1")
	assert.NotNil(t, session1)
	assert.Equal(t, "test-session-1", session1.ID)
	assert.Empty(t, session1.History)

	// Retrieve the same session
	session2 := sm.GetOrCreateSession("test-session-1")
	assert.NotNil(t, session2)
	assert.Equal(t, "test-session-1", session2.ID)

	// Verify it's the same session instance
	assert.Equal(t, session1, session2)
}

// TestSessionManager_GenerateSessionID tests automatic session ID generation
func TestSessionManager_GenerateSessionID(t *testing.T) {
	sm := NewSessionManager()

	// Create session with empty ID
	session1 := sm.GetOrCreateSession("")
	assert.NotNil(t, session1)
	assert.NotEmpty(t, session1.ID)

	// Create another session with empty ID
	// Add a small delay to ensure different timestamps
	time.Sleep(1 * time.Millisecond)
	session2 := sm.GetOrCreateSession("")
	assert.NotNil(t, session2)
	assert.NotEmpty(t, session2.ID)

	// Verify they have different IDs
	assert.NotEqual(t, session1.ID, session2.ID)
}

// TestSessionManager_MultipleSessionsIndependent tests that multiple sessions are independent
func TestSessionManager_MultipleSessionsIndependent(t *testing.T) {
	sm := NewSessionManager()

	// Create multiple sessions
	session1 := sm.GetOrCreateSession("session-1")
	session2 := sm.GetOrCreateSession("session-2")
	session3 := sm.GetOrCreateSession("session-3")

	// Verify they are different instances
	assert.NotEqual(t, session1, session2)
	assert.NotEqual(t, session2, session3)
	assert.NotEqual(t, session1, session3)

	// Verify they have correct IDs
	assert.Equal(t, "session-1", session1.ID)
	assert.Equal(t, "session-2", session2.ID)
	assert.Equal(t, "session-3", session3.ID)
}

// TestGenerateSessionID tests session ID generation
func TestGenerateSessionID(t *testing.T) {
	id1 := generateSessionID()
	
	// Add a small delay to ensure different timestamps
	time.Sleep(1 * time.Millisecond)
	id2 := generateSessionID()

	// Verify IDs are not empty
	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)

	// Verify IDs are different (due to timestamp)
	assert.NotEqual(t, id1, id2)

	// Verify IDs have expected prefix
	assert.Contains(t, id1, "session-")
	assert.Contains(t, id2, "session-")
}

// TestGetFunctionDeclarations tests that function declarations are properly defined
func TestGetFunctionDeclarations(t *testing.T) {
	declarations := getFunctionDeclarations()

	// Verify we have all expected functions
	assert.Len(t, declarations, 13)

	// Verify function names
	functionNames := make(map[string]bool)
	for _, decl := range declarations {
		functionNames[decl.Name] = true
	}

	expectedFunctions := []string{
		"list_products",
		"search_products",
		"get_product",
		"list_customers",
		"search_customers",
		"get_customer",
		"create_order",
		"get_order",
		"list_orders",
		"get_customer_orders",
		"get_sales_stats",
		"get_top_products",
		"get_total_revenue",
	}

	for _, name := range expectedFunctions {
		assert.True(t, functionNames[name], "Missing function declaration: %s", name)
	}

	// Verify specific function has correct structure
	var searchProductsDecl *genai.FunctionDeclaration
	for _, decl := range declarations {
		if decl.Name == "search_products" {
			searchProductsDecl = decl
			break
		}
	}

	assert.NotNil(t, searchProductsDecl)
	assert.Equal(t, "search_products", searchProductsDecl.Name)
	assert.NotEmpty(t, searchProductsDecl.Description)
	assert.NotNil(t, searchProductsDecl.Parameters)
	assert.Contains(t, searchProductsDecl.Parameters.Properties, "query")
	assert.Contains(t, searchProductsDecl.Parameters.Required, "query")
}
