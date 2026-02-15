package services

import (
	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
)

// AnalyticsService handles sales analytics business logic
type AnalyticsService struct {
	store *store.Store
}

// NewAnalyticsService creates a new AnalyticsService
func NewAnalyticsService(store *store.Store) *AnalyticsService {
	return &AnalyticsService{
		store: store,
	}
}

// GetSalesStats returns sales statistics including total orders, revenue, and average order value
func (s *AnalyticsService) GetSalesStats() *models.SalesStats {
	return s.store.GetSalesStats()
}

// GetTopProducts returns top-selling products ranked by quantity sold
func (s *AnalyticsService) GetTopProducts(limit int) []*models.TopProduct {
	// Default limit if not specified or invalid
	if limit <= 0 {
		limit = 10
	}
	return s.store.GetTopProducts(limit)
}

// GetTotalRevenue returns the total revenue from all orders
func (s *AnalyticsService) GetTotalRevenue() float64 {
	stats := s.store.GetSalesStats()
	return stats.TotalRevenue
}
