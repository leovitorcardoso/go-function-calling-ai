package handlers

import (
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

func setupAnalyticsTestRouter() (*gin.Engine, *AnalyticsHandler, *store.Store) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	dataStore := store.NewStore()
	analyticsService := services.NewAnalyticsService(dataStore)
	analyticsHandler := NewAnalyticsHandler(analyticsService)
	return router, analyticsHandler, dataStore
}

// TestGetSalesStats tests retrieving sales statistics
func TestGetSalesStats(t *testing.T) {
	router, handler, _ := setupAnalyticsTestRouter()
	router.GET("/api/analytics/stats", handler.GetSalesStats)

	req, _ := http.NewRequest("GET", "/api/analytics/stats", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var stats models.SalesStats
	err := json.Unmarshal(w.Body.Bytes(), &stats)
	assert.NoError(t, err)

	// Sample data has 3 orders
	assert.Equal(t, 3, stats.TotalOrders)

	// Verify total revenue (order-1: 1029.98, order-2: 349.98, order-3: 39.98)
	expectedRevenue := 1029.98 + 349.98 + 39.98
	assert.InDelta(t, expectedRevenue, stats.TotalRevenue, 0.01)

	// Verify average order value
	expectedAvg := expectedRevenue / 3
	assert.InDelta(t, expectedAvg, stats.AverageOrderValue, 0.01)
}

// TestGetSalesStats_AfterNewOrder tests sales statistics after creating a new order
func TestGetSalesStats_AfterNewOrder(t *testing.T) {
	router, handler, dataStore := setupAnalyticsTestRouter()
	router.GET("/api/analytics/stats", handler.GetSalesStats)

	// Get initial stats
	req1, _ := http.NewRequest("GET", "/api/analytics/stats", nil)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	var initialStats models.SalesStats
	json.Unmarshal(w1.Body.Bytes(), &initialStats)

	// Create a new order
	orderService := services.NewOrderService(dataStore)
	newOrder, err := orderService.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "prod-2", Quantity: 1},
	})
	assert.NoError(t, err)

	// Get updated stats
	req2, _ := http.NewRequest("GET", "/api/analytics/stats", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	var updatedStats models.SalesStats
	json.Unmarshal(w2.Body.Bytes(), &updatedStats)

	// Verify stats updated correctly
	assert.Equal(t, initialStats.TotalOrders+1, updatedStats.TotalOrders)
	assert.InDelta(t, initialStats.TotalRevenue+newOrder.Total, updatedStats.TotalRevenue, 0.01)
}

// TestGetTopProducts tests retrieving top-selling products
func TestGetTopProducts(t *testing.T) {
	router, handler, _ := setupAnalyticsTestRouter()
	router.GET("/api/analytics/top-products", handler.GetTopProducts)

	req, _ := http.NewRequest("GET", "/api/analytics/top-products", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var topProducts []*models.TopProduct
	err := json.Unmarshal(w.Body.Bytes(), &topProducts)
	assert.NoError(t, err)

	// Should return products
	assert.NotEmpty(t, topProducts)

	// Verify products are ordered by quantity sold (descending)
	for i := 0; i < len(topProducts)-1; i++ {
		assert.GreaterOrEqual(t, topProducts[i].TotalQuantitySold, topProducts[i+1].TotalQuantitySold)
	}

	// Verify all products have valid data
	for _, tp := range topProducts {
		assert.NotEmpty(t, tp.ID)
		assert.NotEmpty(t, tp.Name)
		assert.GreaterOrEqual(t, tp.TotalQuantitySold, 0)
		assert.GreaterOrEqual(t, tp.TotalRevenue, 0.0)
	}
}

// TestGetTopProducts_WithLimit tests retrieving top products with a limit parameter
func TestGetTopProducts_WithLimit(t *testing.T) {
	router, handler, _ := setupAnalyticsTestRouter()
	router.GET("/api/analytics/top-products", handler.GetTopProducts)

	req, _ := http.NewRequest("GET", "/api/analytics/top-products?limit=2", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var topProducts []*models.TopProduct
	err := json.Unmarshal(w.Body.Bytes(), &topProducts)
	assert.NoError(t, err)

	// Should return at most 2 products
	assert.LessOrEqual(t, len(topProducts), 2)
}

// TestGetTopProducts_WithInvalidLimit tests retrieving top products with invalid limit
func TestGetTopProducts_WithInvalidLimit(t *testing.T) {
	router, handler, _ := setupAnalyticsTestRouter()
	router.GET("/api/analytics/top-products", handler.GetTopProducts)

	// Test with negative limit (should use default)
	req, _ := http.NewRequest("GET", "/api/analytics/top-products?limit=-1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var topProducts []*models.TopProduct
	err := json.Unmarshal(w.Body.Bytes(), &topProducts)
	assert.NoError(t, err)

	// Should still return products (using default limit)
	assert.NotEmpty(t, topProducts)
}

// TestGetTopProducts_WithZeroLimit tests retrieving top products with zero limit
func TestGetTopProducts_WithZeroLimit(t *testing.T) {
	router, handler, _ := setupAnalyticsTestRouter()
	router.GET("/api/analytics/top-products", handler.GetTopProducts)

	req, _ := http.NewRequest("GET", "/api/analytics/top-products?limit=0", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var topProducts []*models.TopProduct
	err := json.Unmarshal(w.Body.Bytes(), &topProducts)
	assert.NoError(t, err)

	// Should return products with default limit
	assert.NotEmpty(t, topProducts)
}

// TestGetTotalRevenue tests retrieving total revenue
func TestGetTotalRevenue(t *testing.T) {
	router, handler, _ := setupAnalyticsTestRouter()
	router.GET("/api/analytics/revenue", handler.GetTotalRevenue)

	req, _ := http.NewRequest("GET", "/api/analytics/revenue", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]float64
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// Should have total_revenue field
	revenue, exists := response["total_revenue"]
	assert.True(t, exists)

	// Verify total revenue (order-1: 1029.98, order-2: 349.98, order-3: 39.98)
	expectedRevenue := 1029.98 + 349.98 + 39.98
	assert.InDelta(t, expectedRevenue, revenue, 0.01)
}

// TestGetTotalRevenue_AfterNewOrder tests total revenue after creating a new order
func TestGetTotalRevenue_AfterNewOrder(t *testing.T) {
	router, handler, dataStore := setupAnalyticsTestRouter()
	router.GET("/api/analytics/revenue", handler.GetTotalRevenue)

	// Get initial revenue
	req1, _ := http.NewRequest("GET", "/api/analytics/revenue", nil)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	var initialResponse map[string]float64
	json.Unmarshal(w1.Body.Bytes(), &initialResponse)
	initialRevenue := initialResponse["total_revenue"]

	// Create a new order
	orderService := services.NewOrderService(dataStore)
	newOrder, err := orderService.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "prod-2", Quantity: 2},
	})
	assert.NoError(t, err)

	// Get updated revenue
	req2, _ := http.NewRequest("GET", "/api/analytics/revenue", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	var updatedResponse map[string]float64
	json.Unmarshal(w2.Body.Bytes(), &updatedResponse)
	updatedRevenue := updatedResponse["total_revenue"]

	// Verify revenue increased by order total
	assert.InDelta(t, initialRevenue+newOrder.Total, updatedRevenue, 0.01)
}

// TestGetTotalRevenue_WithNoOrders tests total revenue with empty store
func TestGetTotalRevenue_WithNoOrders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Create empty store (no sample data)
	dataStore := &store.Store{}
	analyticsService := services.NewAnalyticsService(dataStore)
	analyticsHandler := NewAnalyticsHandler(analyticsService)

	router.GET("/api/analytics/revenue", analyticsHandler.GetTotalRevenue)

	req, _ := http.NewRequest("GET", "/api/analytics/revenue", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]float64
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// Should return 0 revenue
	revenue := response["total_revenue"]
	assert.Equal(t, 0.0, revenue)
}

// TestAnalyticsEndpoints_Integration tests all analytics endpoints together
func TestAnalyticsEndpoints_Integration(t *testing.T) {
	router, handler, dataStore := setupAnalyticsTestRouter()
	router.GET("/api/analytics/stats", handler.GetSalesStats)
	router.GET("/api/analytics/top-products", handler.GetTopProducts)
	router.GET("/api/analytics/revenue", handler.GetTotalRevenue)

	// Create several orders to generate analytics data
	orderService := services.NewOrderService(dataStore)

	// Order 1: Customer 1 buys 3 of prod-2
	orderService.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "prod-2", Quantity: 3},
	})

	// Order 2: Customer 2 buys 5 of prod-5
	orderService.CreateOrder("cust-2", []models.OrderItem{
		{ProductID: "prod-5", Quantity: 5},
	})

	// Test stats endpoint
	req1, _ := http.NewRequest("GET", "/api/analytics/stats", nil)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusOK, w1.Code)

	var stats models.SalesStats
	json.Unmarshal(w1.Body.Bytes(), &stats)
	assert.Equal(t, 5, stats.TotalOrders) // 3 sample + 2 new

	// Test top products endpoint
	req2, _ := http.NewRequest("GET", "/api/analytics/top-products", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)

	var topProducts []*models.TopProduct
	json.Unmarshal(w2.Body.Bytes(), &topProducts)
	assert.NotEmpty(t, topProducts)

	// Test revenue endpoint
	req3, _ := http.NewRequest("GET", "/api/analytics/revenue", nil)
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)
	assert.Equal(t, http.StatusOK, w3.Code)

	var revenueResp map[string]float64
	json.Unmarshal(w3.Body.Bytes(), &revenueResp)
	assert.Greater(t, revenueResp["total_revenue"], 0.0)

	// Verify consistency: revenue from stats should match revenue endpoint
	assert.InDelta(t, stats.TotalRevenue, revenueResp["total_revenue"], 0.01)
}
