package services

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// TestProperty19_FunctionCallsAreExecutedCorrectly tests that function calls are executed correctly
// **Validates: Requirements 6.3**
// Feature: go-function-calling-ai, Property 19: Function Calls Are Executed Correctly
func TestProperty19_FunctionCallsAreExecutedCorrectly(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("function calls with valid name and arguments are executed and return results", 
		prop.ForAll(
			func(functionName string, argValue string) bool {
				// Create a mock function handler that returns the argument
				called := false
				var receivedArgs map[string]interface{}
				
				handler := func(args map[string]interface{}) (interface{}, error) {
					called = true
					receivedArgs = args
					return map[string]interface{}{
						"result": argValue,
					}, nil
				}

				// Create a minimal GeminiService (without actual Gemini client)
				gs := &GeminiService{
					functionHandlers: make(map[string]FunctionHandler),
				}

				// Register the handler
				gs.RegisterFunctionHandlers(map[string]FunctionHandler{
					functionName: handler,
				})

				// Execute the function call
				args := map[string]interface{}{
					"test_arg": argValue,
				}
				result, err := gs.executeFunctionCall(functionName, args)

				// Verify the function was called
				if !called {
					return false
				}

				// Verify no error occurred
				if err != nil {
					return false
				}

				// Verify the result contains the expected value
				if result == nil {
					return false
				}

				resultValue, ok := result["result"]
				if !ok {
					return false
				}

				// Verify the result matches what we returned
				if resultValue != argValue {
					return false
				}

				// Verify the arguments were passed correctly
				if receivedArgs == nil {
					return false
				}

				receivedValue, ok := receivedArgs["test_arg"]
				if !ok || receivedValue != argValue {
					return false
				}

				return true
			},
			gen.Identifier(),      // Generate valid function names
			gen.AlphaString(),     // Generate string arguments
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty20_FunctionExecutionErrorsAreReported tests that function execution errors are reported
// **Validates: Requirements 6.6**
// Feature: go-function-calling-ai, Property 20: Function Execution Errors Are Reported
func TestProperty20_FunctionExecutionErrorsAreReported(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("function execution errors are returned to caller", 
		prop.ForAll(
			func(functionName string, errorMsg string) bool {
				// Skip empty error messages
				if errorMsg == "" {
					return true
				}

				// Create a mock function handler that returns an error
				handler := func(args map[string]interface{}) (interface{}, error) {
					return nil, &testError{msg: errorMsg}
				}

				// Create a minimal GeminiService
				gs := &GeminiService{
					functionHandlers: make(map[string]FunctionHandler),
				}

				// Register the handler
				gs.RegisterFunctionHandlers(map[string]FunctionHandler{
					functionName: handler,
				})

				// Execute the function call
				args := map[string]interface{}{}
				result, err := gs.executeFunctionCall(functionName, args)

				// Verify an error was returned
				if err == nil {
					return false
				}

				// Verify the error message contains our error
				if err.Error() != errorMsg {
					return false
				}

				// Verify result is nil when error occurs
				if result != nil {
					return false
				}

				return true
			},
			gen.Identifier(),      // Generate valid function names
			gen.AlphaString().SuchThat(func(s string) bool { return s != "" }), // Non-empty error messages
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty21_SessionContextPreservation tests that session context is preserved
// **Validates: Requirements 6.7**
// Feature: go-function-calling-ai, Property 21: Session Context Preservation
func TestProperty21_SessionContextPreservation(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("session context is preserved across requests with same session ID", 
		prop.ForAll(
			func(sessionID string) bool {
				// Skip empty session IDs
				if sessionID == "" {
					return true
				}

				// Create a session manager
				sm := NewSessionManager()

				// Get or create session multiple times with same ID
				session1 := sm.GetOrCreateSession(sessionID)
				session2 := sm.GetOrCreateSession(sessionID)
				session3 := sm.GetOrCreateSession(sessionID)

				// Verify all returned sessions have the same ID
				if session1.ID != sessionID || session2.ID != sessionID || session3.ID != sessionID {
					return false
				}

				// Verify they are the same session instance (same pointer)
				if session1 != session2 || session2 != session3 {
					return false
				}

				// Verify session history is shared
				// Add something to history through session1
				session1.mu.Lock()
				session1.History = append(session1.History, nil) // Add a nil entry as marker
				historyLen := len(session1.History)
				session1.mu.Unlock()

				// Verify session2 sees the same history
				session2.mu.RLock()
				session2HistoryLen := len(session2.History)
				session2.mu.RUnlock()

				if historyLen != session2HistoryLen {
					return false
				}

				return true
			},
			gen.Identifier(), // Generate valid session IDs
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// testError is a simple error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
