package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/handlers"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// setupTestRouter creates a test router with all routes registered
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	
	// Initialize store and services
	dataStore := store.NewStore()
	productService := services.NewProductService(dataStore)
	customerService := services.NewCustomerService(dataStore)
	orderService := services.NewOrderService(dataStore)
	analyticsService := services.NewAnalyticsService(dataStore)
	
	// Initialize handlers
	productHandler := handlers.NewProductHandler(productService)
	customerHandler := handlers.NewCustomerHandler(customerService)
	orderHandler := handlers.NewOrderHandler(orderService)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)
	
	// Create router
	router := gin.New()
	
	// Register routes
	api := router.Group("/api")
	{
		handlers.RegisterProductRoutes(api, productHandler)
		handlers.RegisterCustomerRoutes(api, customerHandler)
		handlers.RegisterOrderRoutes(api, orderHandler, customerHandler)
		handlers.RegisterAnalyticsRoutes(api, analyticsHandler)
	}
	
	return router
}

// TestIntegration_ProductFlow tests the complete product workflow
func TestIntegration_ProductFlow(t *testing.T) {
	router := setupTestRouter()
	
	// Test 1: List all products
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/products", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var products []*models.Product
	err := json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(products), 5)
	
	// Test 2: Get specific product
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/products/prod-1", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var product models.Product
	err = json.Unmarshal(w.Body.Bytes(), &product)
	assert.NoError(t, err)
	assert.Equal(t, "prod-1", product.ID)
	assert.Equal(t, "Laptop", product.Name)
	
	// Test 3: Search products
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/products/search?q=laptop", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var searchResults []*models.Product
	err = json.Unmarshal(w.Body.Bytes(), &searchResults)
	assert.NoError(t, err)
	assert.Greater(t, len(searchResults), 0)
	
	// Test 4: Get non-existent product
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/products/invalid-id", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestIntegration_CustomerFlow tests the complete customer workflow
func TestIntegration_CustomerFlow(t *testing.T) {
	router := setupTestRouter()
	
	// Test 1: List all customers
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/customers", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var customers []*models.Customer
	err := json.Unmarshal(w.Body.Bytes(), &customers)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(customers), 5)
	
	// Test 2: Get specific customer
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/customers/cust-1", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var customer models.Customer
	err = json.Unmarshal(w.Body.Bytes(), &customer)
	assert.NoError(t, err)
	assert.Equal(t, "cust-1", customer.ID)
	
	// Test 3: Search customers
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/customers/search?q=john", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var searchResults []*models.Customer
	err = json.Unmarshal(w.Body.Bytes(), &searchResults)
	assert.NoError(t, err)
	assert.Greater(t, len(searchResults), 0)
}

// TestIntegration_OrderFlow tests the complete order workflow
func TestIntegration_OrderFlow(t *testing.T) {
	router := setupTestRouter()
	
	// Test 1: Create a valid order
	orderRequest := map[string]interface{}{
		"customer_id": "cust-1",
		"items": []map[string]interface{}{
			{"product_id": "prod-2", "quantity": 2},
		},
	}
	body, _ := json.Marshal(orderRequest)
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusCreated, w.Code)
	var order models.Order
	err := json.Unmarshal(w.Body.Bytes(), &order)
	assert.NoError(t, err)
	assert.NotEmpty(t, order.ID)
	assert.Equal(t, "cust-1", order.CustomerID)
	assert.Equal(t, 1, len(order.Items))
	
	// Test 2: Get the created order
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/orders/"+order.ID, nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Test 3: List all orders
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/orders", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var orders []*models.Order
	err = json.Unmarshal(w.Body.Bytes(), &orders)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(orders), 4) // 3 initial + 1 created
	
	// Test 4: Get customer orders
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/customers/cust-1/orders", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var customerOrders []*models.Order
	err = json.Unmarshal(w.Body.Bytes(), &customerOrders)
	assert.NoError(t, err)
	assert.Greater(t, len(customerOrders), 0)
}

// TestIntegration_OrderValidation tests order validation scenarios
func TestIntegration_OrderValidation(t *testing.T) {
	router := setupTestRouter()
	
	// Test 1: Invalid customer ID
	orderRequest := map[string]interface{}{
		"customer_id": "invalid-customer",
		"items": []map[string]interface{}{
			{"product_id": "prod-1", "quantity": 1},
		},
	}
	body, _ := json.Marshal(orderRequest)
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	// Test 2: Invalid product ID
	orderRequest = map[string]interface{}{
		"customer_id": "cust-1",
		"items": []map[string]interface{}{
			{"product_id": "invalid-product", "quantity": 1},
		},
	}
	body, _ = json.Marshal(orderRequest)
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	// Test 3: Insufficient stock
	orderRequest = map[string]interface{}{
		"customer_id": "cust-1",
		"items": []map[string]interface{}{
			{"product_id": "prod-1", "quantity": 10000},
		},
	}
	body, _ = json.Marshal(orderRequest)
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestIntegration_AnalyticsFlow tests the analytics workflow
func TestIntegration_AnalyticsFlow(t *testing.T) {
	router := setupTestRouter()
	
	// Test 1: Get sales statistics
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/analytics/stats", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var stats models.SalesStats
	err := json.Unmarshal(w.Body.Bytes(), &stats)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, stats.TotalOrders, 3)
	assert.Greater(t, stats.TotalRevenue, 0.0)
	
	// Test 2: Get top products
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/analytics/top-products", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var topProducts []*models.TopProduct
	err = json.Unmarshal(w.Body.Bytes(), &topProducts)
	assert.NoError(t, err)
	assert.Greater(t, len(topProducts), 0)
	
	// Test 3: Get total revenue
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/analytics/revenue", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	var revenue map[string]float64
	err = json.Unmarshal(w.Body.Bytes(), &revenue)
	assert.NoError(t, err)
	assert.Greater(t, revenue["total_revenue"], 0.0)
}

// TestIntegration_ErrorHandling tests error handling across the stack
func TestIntegration_ErrorHandling(t *testing.T) {
	router := setupTestRouter()
	
	// Test 1: Malformed JSON
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBufferString("{invalid json}"))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	// Test 2: Missing required fields
	orderRequest := map[string]interface{}{
		"items": []map[string]interface{}{
			{"product_id": "prod-1", "quantity": 1},
		},
	}
	body, _ := json.Marshal(orderRequest)
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	// Test 3: Invalid route
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/invalid-route", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestIntegration_EndToEndScenario tests a complete user scenario
func TestIntegration_EndToEndScenario(t *testing.T) {
	router := setupTestRouter()
	
	// Scenario: User browses products, creates an order, and checks analytics
	
	// Step 1: Browse products
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/products", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Step 2: Search for a specific product
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/products/search?q=mouse", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Step 3: Get product details
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/products/prod-2", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Step 4: Create an order
	orderRequest := map[string]interface{}{
		"customer_id": "cust-2",
		"items": []map[string]interface{}{
			{"product_id": "prod-2", "quantity": 3},
			{"product_id": "prod-5", "quantity": 2},
		},
	}
	body, _ := json.Marshal(orderRequest)
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)
	
	var order models.Order
	json.Unmarshal(w.Body.Bytes(), &order)
	
	// Step 5: Check order was created
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/orders/"+order.ID, nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Step 6: Check customer's order history
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/customers/cust-2/orders", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Step 7: Check updated analytics
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/analytics/stats", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Step 8: Check top products
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/analytics/top-products", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
