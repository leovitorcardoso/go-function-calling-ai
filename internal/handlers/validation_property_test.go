package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func init() {
	// Set Gin to test mode to reduce noise in test output
	gin.SetMode(gin.TestMode)
}

// **Validates: Requirements 7.1**
// Property 22: Malformed JSON Returns 400 Error
// For any endpoint receiving malformed JSON in the request body,
// the API should return a 400 status code with details about the parsing error.
func TestProperty_MalformedJSONReturns400Error(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("malformed JSON returns 400 with error details",
		prop.ForAll(
			func(malformedJSON string) bool {
				// Skip valid JSON strings
				var js json.RawMessage
				if json.Unmarshal([]byte(malformedJSON), &js) == nil {
					return true
				}

				// Create test server with order handler (POST endpoint)
				store := store.NewStore()
				orderService := services.NewOrderService(store)
				handler := NewOrderHandler(orderService)

				router := gin.New()
				router.POST("/api/orders", handler.CreateOrder)

				// Send malformed JSON
				req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBufferString(malformedJSON))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Should return 400 status code
				if w.Code != http.StatusBadRequest {
					t.Logf("Expected status 400 for malformed JSON, got %d", w.Code)
					return false
				}

				// Should return ErrorResponse with error details
				var errResp models.ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
					t.Logf("Failed to parse error response: %v", err)
					return false
				}

				if errResp.Error == "" {
					t.Logf("Expected non-empty error message")
					return false
				}

				return true
			},
			genMalformedJSON(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// **Validates: Requirements 7.2**
// Property 23: Missing Required Fields Returns 400 Error
// For any request missing required fields, the API should return
// a 400 status code with a list of the missing fields.
func TestProperty_MissingRequiredFieldsReturns400Error(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("missing required fields returns 400 with error details",
		prop.ForAll(
			func(includeCustomerID bool, includeItems bool) bool {
				// Skip the case where all fields are present
				if includeCustomerID && includeItems {
					return true
				}

				// Create test server
				store := store.NewStore()
				orderService := services.NewOrderService(store)
				handler := NewOrderHandler(orderService)

				router := gin.New()
				router.POST("/api/orders", handler.CreateOrder)

				// Build request with missing fields
				reqBody := make(map[string]interface{})
				if includeCustomerID {
					reqBody["customer_id"] = "customer-1"
				}
				if includeItems {
					reqBody["items"] = []map[string]interface{}{
						{"product_id": "product-1", "quantity": 1},
					}
				}

				jsonBody, _ := json.Marshal(reqBody)
				req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBuffer(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Should return 400 status code
				if w.Code != http.StatusBadRequest {
					t.Logf("Expected status 400 for missing fields, got %d", w.Code)
					return false
				}

				// Should return ErrorResponse
				var errResp models.ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
					t.Logf("Failed to parse error response: %v", err)
					return false
				}

				if errResp.Error == "" {
					t.Logf("Expected non-empty error message")
					return false
				}

				return true
			},
			gen.Bool(),
			gen.Bool(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// **Validates: Requirements 7.4**
// Property 24: Type Mismatches Return Validation Errors
// For any request with fields that have incorrect data types,
// the API should return appropriate validation errors indicating the type mismatches.
func TestProperty_TypeMismatchesReturnValidationErrors(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("type mismatches return validation errors",
		prop.ForAll(
			func(quantityAsString string) bool {
				// Create test server
				store := store.NewStore()
				orderService := services.NewOrderService(store)
				handler := NewOrderHandler(orderService)

				router := gin.New()
				router.POST("/api/orders", handler.CreateOrder)

				// Build request with wrong type for quantity (string instead of int)
				reqBody := map[string]interface{}{
					"customer_id": "customer-1",
					"items": []map[string]interface{}{
						{
							"product_id": "product-1",
							"quantity":   quantityAsString, // Wrong type
						},
					},
				}

				jsonBody, _ := json.Marshal(reqBody)
				req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBuffer(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Should return 400 status code
				if w.Code != http.StatusBadRequest {
					t.Logf("Expected status 400 for type mismatch, got %d", w.Code)
					return false
				}

				// Should return ErrorResponse
				var errResp models.ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
					t.Logf("Failed to parse error response: %v", err)
					return false
				}

				if errResp.Error == "" {
					t.Logf("Expected non-empty error message")
					return false
				}

				return true
			},
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// **Validates: Requirements 7.5**
// Property 25: Business Rule Violations Return Descriptive Errors
// For any request that violates business rules (negative quantities, invalid email formats, etc.),
// the API should return descriptive validation errors explaining the violations.
func TestProperty_BusinessRuleViolationsReturnDescriptiveErrors(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("negative quantities return descriptive errors",
		prop.ForAll(
			func(quantity int) bool {
				// Only test negative and zero quantities
				if quantity > 0 {
					return true
				}

				// Create test server
				store := store.NewStore()
				orderService := services.NewOrderService(store)
				handler := NewOrderHandler(orderService)

				router := gin.New()
				router.POST("/api/orders", handler.CreateOrder)

				// Build request with invalid quantity
				reqBody := CreateOrderRequest{
					CustomerID: "customer-1",
					Items: []models.OrderItem{
						{ProductID: "product-1", Quantity: quantity},
					},
				}

				jsonBody, _ := json.Marshal(reqBody)
				req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBuffer(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Should return 400 status code
				if w.Code != http.StatusBadRequest {
					t.Logf("Expected status 400 for invalid quantity %d, got %d", quantity, w.Code)
					return false
				}

				// Should return ErrorResponse with descriptive error
				var errResp models.ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
					t.Logf("Failed to parse error response: %v", err)
					return false
				}

				if errResp.Error == "" {
					t.Logf("Expected non-empty error message")
					return false
				}

				return true
			},
			gen.IntRange(-1000, 0),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// **Validates: Requirements 5.4**
// Property 16: Client Errors Return 4xx Status Codes
// For any request that fails due to client error (invalid input, missing fields, validation failure),
// the API should return a 4xx status code with a descriptive error message.
func TestProperty_ClientErrorsReturn4xxStatusCodes(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("invalid product ID returns 4xx status code",
		prop.ForAll(
			func(invalidID string) bool {
				// Skip empty IDs (handled separately)
				if strings.TrimSpace(invalidID) == "" {
					return true
				}

				// Create test server
				store := store.NewStore()
				productService := services.NewProductService(store)
				handler := NewProductHandler(productService)

				router := gin.New()
				router.GET("/api/products/:id", handler.GetProduct)

				// Get all valid IDs
				validProducts := store.ListProducts()
				validIDs := make(map[string]bool)
				for _, p := range validProducts {
					validIDs[p.ID] = true
				}

				// Skip if ID happens to be valid
				if validIDs[invalidID] {
					return true
				}

				// Request invalid product
				req := httptest.NewRequest(http.MethodGet, "/api/products/"+invalidID, nil)
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Should return 4xx status code
				if w.Code < 400 || w.Code >= 500 {
					t.Logf("Expected 4xx status code for invalid ID, got %d", w.Code)
					return false
				}

				// Should return ErrorResponse
				var errResp models.ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
					t.Logf("Failed to parse error response: %v", err)
					return false
				}

				if errResp.Error == "" {
					t.Logf("Expected non-empty error message")
					return false
				}

				return true
			},
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// **Validates: Requirements 5.6**
// Property 17: JSON Round Trip
// For any endpoint, sending a valid JSON request should result in
// a valid JSON response that can be parsed without errors.
func TestProperty_JSONRoundTrip(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("valid JSON requests return valid JSON responses",
		prop.ForAll(
			func(customerID string, productID string, quantity int) bool {
				// Ensure valid inputs for a successful request
				if strings.TrimSpace(customerID) == "" || strings.TrimSpace(productID) == "" || quantity <= 0 {
					return true
				}

				// Create test server
				store := store.NewStore()
				orderService := services.NewOrderService(store)
				handler := NewOrderHandler(orderService)

				router := gin.New()
				router.POST("/api/orders", handler.CreateOrder)

				// Build valid request
				reqBody := CreateOrderRequest{
					CustomerID: customerID,
					Items: []models.OrderItem{
						{ProductID: productID, Quantity: quantity},
					},
				}

				jsonBody, _ := json.Marshal(reqBody)
				req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBuffer(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Response should be valid JSON (either success or error)
				var response interface{}
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Logf("Failed to parse JSON response: %v", err)
					return false
				}

				return true
			},
			gen.AnyString(),
			gen.AnyString(),
			gen.IntRange(1, 100),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// **Validates: Requirements 5.7**
// Property 18: Invalid Data Returns Validation Errors
// For any request with invalid data (wrong types, missing required fields, business rule violations),
// the API should return validation errors describing the issues.
func TestProperty_InvalidDataReturnsValidationErrors(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("empty customer ID returns validation error",
		prop.ForAll(
			func() bool {
				// Create test server
				store := store.NewStore()
				orderService := services.NewOrderService(store)
				handler := NewOrderHandler(orderService)

				router := gin.New()
				router.POST("/api/orders", handler.CreateOrder)

				// Build request with empty customer ID
				reqBody := CreateOrderRequest{
					CustomerID: "",
					Items: []models.OrderItem{
						{ProductID: "product-1", Quantity: 1},
					},
				}

				jsonBody, _ := json.Marshal(reqBody)
				req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBuffer(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Should return 400 status code
				if w.Code != http.StatusBadRequest {
					t.Logf("Expected status 400 for empty customer ID, got %d", w.Code)
					return false
				}

				// Should return ErrorResponse with validation error
				var errResp models.ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
					t.Logf("Failed to parse error response: %v", err)
					return false
				}

				if errResp.Error == "" {
					t.Logf("Expected non-empty error message")
					return false
				}

				return true
			},
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Generator for malformed JSON strings
func genMalformedJSON() gopter.Gen {
	return gen.OneGenOf(
		gen.Const("{invalid json}"),
		gen.Const("{\"key\": }"),
		gen.Const("{\"key\": \"value\""),
		gen.Const("not json at all"),
		gen.Const("{\"key\": \"value\",}"),
		gen.Const("[1, 2, 3,]"),
		gen.Const("{"),
		gen.Const("}"),
		gen.Const("["),
		gen.Const("]"),
		gen.Const("null,"),
		gen.Const("{\"a\":\"b\"\"c\"}"),
	)
}
