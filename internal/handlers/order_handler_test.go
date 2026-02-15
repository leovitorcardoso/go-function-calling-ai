package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupOrderTestRouter() (*gin.Engine, *OrderHandler, *store.Store) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	dataStore := store.NewStore()
	orderService := services.NewOrderService(dataStore)
	orderHandler := NewOrderHandler(orderService)
	return router, orderHandler, dataStore
}

// TestCreateOrder_ValidOrder tests creating a valid order
func TestCreateOrder_ValidOrder(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "cust-1",
		Items: []models.OrderItem{
			{ProductID: "prod-1", Quantity: 2},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var order models.Order
	err := json.Unmarshal(w.Body.Bytes(), &order)
	assert.NoError(t, err)
	assert.NotEmpty(t, order.ID)
	assert.Equal(t, "cust-1", order.CustomerID)
	assert.Len(t, order.Items, 1)
}

// TestCreateOrder_InvalidCustomerID tests creating order with invalid customer ID
func TestCreateOrder_InvalidCustomerID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "invalid-customer",
		Items: []models.OrderItem{
			{ProductID: "prod-1", Quantity: 2},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.Contains(t, errResp.Error, "failed")
}

// TestCreateOrder_InvalidProductID tests creating order with invalid product ID
func TestCreateOrder_InvalidProductID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "cust-1",
		Items: []models.OrderItem{
			{ProductID: "invalid-product", Quantity: 2},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestCreateOrder_InsufficientStock tests creating order with insufficient stock
func TestCreateOrder_InsufficientStock(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "cust-1",
		Items: []models.OrderItem{
			{ProductID: "prod-1", Quantity: 10000}, // Exceeds available stock
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.Contains(t, errResp.Details[0], "insufficient stock")
}

// TestCreateOrder_EmptyItems tests creating order with no items
func TestCreateOrder_EmptyItems(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "cust-1",
		Items:      []models.OrderItem{},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestCreateOrder_MalformedJSON tests creating order with malformed JSON
func TestCreateOrder_MalformedJSON(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBufferString("{invalid json}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid request body", errResp.Error)
}

// TestListOrders tests listing all orders
func TestListOrders(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/orders", handler.ListOrders)

	req, _ := http.NewRequest("GET", "/api/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var orders []*models.Order
	err := json.Unmarshal(w.Body.Bytes(), &orders)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(orders), 3) // At least 3 sample orders
}

// TestGetOrder_ValidID tests getting an order by valid ID
func TestGetOrder_ValidID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/orders/:id", handler.GetOrder)

	req, _ := http.NewRequest("GET", "/api/orders/order-1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var order models.Order
	err := json.Unmarshal(w.Body.Bytes(), &order)
	assert.NoError(t, err)
	assert.Equal(t, "order-1", order.ID)
}

// TestGetOrder_InvalidID tests getting an order with invalid ID
func TestGetOrder_InvalidID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/orders/:id", handler.GetOrder)

	req, _ := http.NewRequest("GET", "/api/orders/invalid-order", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.Equal(t, "Order not found", errResp.Error)
}

// TestGetOrder_EmptyID tests getting an order with empty ID
func TestGetOrder_EmptyID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/orders/:id", handler.GetOrder)

	req, _ := http.NewRequest("GET", "/api/orders/", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Empty ID should result in 404 (route not matched)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestGetCustomerOrders_ValidCustomerID tests getting orders for a valid customer
func TestGetCustomerOrders_ValidCustomerID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/customers/:id/orders", handler.GetCustomerOrders)

	req, _ := http.NewRequest("GET", "/api/customers/cust-1/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var orders []*models.Order
	err := json.Unmarshal(w.Body.Bytes(), &orders)
	assert.NoError(t, err)
	// Verify all orders belong to cust-1
	for _, order := range orders {
		assert.Equal(t, "cust-1", order.CustomerID)
	}
}

// TestGetCustomerOrders_EmptyID tests getting orders with empty customer ID
func TestGetCustomerOrders_EmptyID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/customers/:id/orders", handler.GetCustomerOrders)

	req, _ := http.NewRequest("GET", "/api/customers//orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Empty ID gets matched by Gin and returns validation error (400)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestGetCustomerOrders_NoOrders tests getting orders for customer with no orders
func TestGetCustomerOrders_NoOrders(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/customers/:id/orders", handler.GetCustomerOrders)

	req, _ := http.NewRequest("GET", "/api/customers/cust-5/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var orders []*models.Order
	err := json.Unmarshal(w.Body.Bytes(), &orders)
	assert.NoError(t, err)
	// cust-5 should have no orders (or very few)
	assert.GreaterOrEqual(t, 1, len(orders))
}

// TestCreateOrder_MultipleItems tests creating order with multiple items
func TestCreateOrder_MultipleItems(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "cust-2",
		Items: []models.OrderItem{
			{ProductID: "prod-2", Quantity: 3},
			{ProductID: "prod-5", Quantity: 5},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var order models.Order
	err := json.Unmarshal(w.Body.Bytes(), &order)
	assert.NoError(t, err)
	assert.NotEmpty(t, order.ID)
	assert.Equal(t, "cust-2", order.CustomerID)
	assert.Len(t, order.Items, 2)
	assert.Greater(t, order.Total, 0.0)
}

// TestCreateOrder_ZeroQuantity tests creating order with zero quantity
func TestCreateOrder_ZeroQuantity(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "cust-1",
		Items: []models.OrderItem{
			{ProductID: "prod-1", Quantity: 0},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.NotEmpty(t, errResp.Error)
}

// TestCreateOrder_NegativeQuantity tests creating order with negative quantity
func TestCreateOrder_NegativeQuantity(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "cust-1",
		Items: []models.OrderItem{
			{ProductID: "prod-1", Quantity: -5},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.NotEmpty(t, errResp.Error)
}

// TestCreateOrder_EmptyCustomerID tests creating order with empty customer ID
func TestCreateOrder_EmptyCustomerID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "",
		Items: []models.OrderItem{
			{ProductID: "prod-1", Quantity: 2},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestCreateOrder_EmptyProductID tests creating order with empty product ID
func TestCreateOrder_EmptyProductID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	reqBody := CreateOrderRequest{
		CustomerID: "cust-1",
		Items: []models.OrderItem{
			{ProductID: "", Quantity: 2},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestCreateOrder_StockDecreasesAfterOrder tests that stock decreases after order creation
func TestCreateOrder_StockDecreasesAfterOrder(t *testing.T) {
	router, handler, dataStore := setupOrderTestRouter()
	router.POST("/api/orders", handler.CreateOrder)

	// Get initial stock
	product, _ := dataStore.GetProduct("prod-2")
	initialStock := product.Stock

	reqBody := CreateOrderRequest{
		CustomerID: "cust-1",
		Items: []models.OrderItem{
			{ProductID: "prod-2", Quantity: 5},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	// Verify stock decreased
	productAfter, _ := dataStore.GetProduct("prod-2")
	assert.Equal(t, initialStock-5, productAfter.Stock)
}

// TestListOrders_ReturnsAllOrders tests that list orders returns all orders
func TestListOrders_ReturnsAllOrders(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/orders", handler.ListOrders)
	router.POST("/api/orders", handler.CreateOrder)

	// Get initial count
	req1, _ := http.NewRequest("GET", "/api/orders", nil)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	var initialOrders []*models.Order
	json.Unmarshal(w1.Body.Bytes(), &initialOrders)
	initialCount := len(initialOrders)

	// Create a new order
	reqBody := CreateOrderRequest{
		CustomerID: "cust-3",
		Items: []models.OrderItem{
			{ProductID: "prod-4", Quantity: 1},
		},
	}
	body, _ := json.Marshal(reqBody)
	req2, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	// List orders again
	req3, _ := http.NewRequest("GET", "/api/orders", nil)
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)

	var finalOrders []*models.Order
	json.Unmarshal(w3.Body.Bytes(), &finalOrders)

	// Should have one more order
	assert.Equal(t, initialCount+1, len(finalOrders))
}

// TestGetOrder_ReturnsCompleteOrderDetails tests that get order returns complete details
func TestGetOrder_ReturnsCompleteOrderDetails(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/orders/:id", handler.GetOrder)

	req, _ := http.NewRequest("GET", "/api/orders/order-1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var order models.Order
	err := json.Unmarshal(w.Body.Bytes(), &order)
	assert.NoError(t, err)
	assert.Equal(t, "order-1", order.ID)
	assert.NotEmpty(t, order.CustomerID)
	assert.NotEmpty(t, order.Items)
	assert.Greater(t, order.Total, 0.0)
	assert.NotEmpty(t, order.Status)
	assert.False(t, order.CreatedAt.IsZero())
}

// TestGetCustomerOrders_ReturnsOnlyCustomerOrders tests that customer orders endpoint returns only that customer's orders
func TestGetCustomerOrders_ReturnsOnlyCustomerOrders(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/customers/:id/orders", handler.GetCustomerOrders)
	router.POST("/api/orders", handler.CreateOrder)

	// Create orders for cust-2
	reqBody1 := CreateOrderRequest{
		CustomerID: "cust-2",
		Items: []models.OrderItem{
			{ProductID: "prod-2", Quantity: 1},
		},
	}
	body1, _ := json.Marshal(reqBody1)
	req1, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body1))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	// Create order for cust-3
	reqBody2 := CreateOrderRequest{
		CustomerID: "cust-3",
		Items: []models.OrderItem{
			{ProductID: "prod-3", Quantity: 1},
		},
	}
	body2, _ := json.Marshal(reqBody2)
	req2, _ := http.NewRequest("POST", "/api/orders", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	// Get orders for cust-2
	req3, _ := http.NewRequest("GET", "/api/customers/cust-2/orders", nil)
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)

	assert.Equal(t, http.StatusOK, w3.Code)

	var orders []*models.Order
	err := json.Unmarshal(w3.Body.Bytes(), &orders)
	assert.NoError(t, err)

	// All orders should belong to cust-2
	for _, order := range orders {
		assert.Equal(t, "cust-2", order.CustomerID)
	}

	// Should have at least the order we just created
	assert.GreaterOrEqual(t, len(orders), 1)
}

// TestGetCustomerOrders_InvalidCustomerID tests getting orders for invalid customer
func TestGetCustomerOrders_InvalidCustomerID(t *testing.T) {
	router, handler, _ := setupOrderTestRouter()
	router.GET("/api/customers/:id/orders", handler.GetCustomerOrders)

	req, _ := http.NewRequest("GET", "/api/customers/invalid-customer/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Should return 200 with empty array (customer might not exist but query is valid)
	assert.Equal(t, http.StatusOK, w.Code)

	var orders []*models.Order
	err := json.Unmarshal(w.Body.Bytes(), &orders)
	assert.NoError(t, err)
	// Should return empty array for non-existent customer
	assert.Equal(t, 0, len(orders))
}
