package handlers

import (
	"net/http"
	"strconv"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/gin-gonic/gin"
)

// AnalyticsHandler handles HTTP requests for analytics operations
type AnalyticsHandler struct {
	service *services.AnalyticsService
}

// NewAnalyticsHandler creates a new AnalyticsHandler
func NewAnalyticsHandler(service *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{
		service: service,
	}
}

// GetSalesStats handles GET /api/analytics/stats - get sales statistics
func (h *AnalyticsHandler) GetSalesStats(c *gin.Context) {
	stats := h.service.GetSalesStats()
	c.JSON(http.StatusOK, stats)
}

// GetTopProducts handles GET /api/analytics/top-products - get top-selling products
func (h *AnalyticsHandler) GetTopProducts(c *gin.Context) {
	// Parse optional limit query parameter
	limit := 10 // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	topProducts := h.service.GetTopProducts(limit)
	c.JSON(http.StatusOK, topProducts)
}

// GetTotalRevenue handles GET /api/analytics/revenue - get total revenue
func (h *AnalyticsHandler) GetTotalRevenue(c *gin.Context) {
	revenue := h.service.GetTotalRevenue()
	c.JSON(http.StatusOK, gin.H{
		"total_revenue": revenue,
	})
}
