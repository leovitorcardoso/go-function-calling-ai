package handlers

import (
	"github.com/gin-gonic/gin"
)

// RegisterProductRoutes registers all product-related routes
func RegisterProductRoutes(router *gin.RouterGroup, handler *ProductHandler) {
	products := router.Group("/products")
	{
		products.GET("", handler.ListProducts)           // GET /api/products
		products.GET("/search", handler.SearchProducts)  // GET /api/products/search?q=query
		products.GET("/:id", handler.GetProduct)         // GET /api/products/:id
	}
}

// RegisterCustomerRoutes registers all customer-related routes
func RegisterCustomerRoutes(router *gin.RouterGroup, handler *CustomerHandler) {
	customers := router.Group("/customers")
	{
		customers.GET("", handler.ListCustomers)           // GET /api/customers
		customers.GET("/search", handler.SearchCustomers)  // GET /api/customers/search?q=query
		customers.GET("/:id", handler.GetCustomer)         // GET /api/customers/:id
	}
}

// RegisterOrderRoutes registers all order-related routes
func RegisterOrderRoutes(router *gin.RouterGroup, orderHandler *OrderHandler, customerHandler *CustomerHandler) {
	orders := router.Group("/orders")
	{
		orders.POST("", orderHandler.CreateOrder)      // POST /api/orders
		orders.GET("", orderHandler.ListOrders)        // GET /api/orders
		orders.GET("/:id", orderHandler.GetOrder)      // GET /api/orders/:id
	}

	// Customer orders endpoint
	customers := router.Group("/customers")
	{
		customers.GET("/:id/orders", orderHandler.GetCustomerOrders) // GET /api/customers/:id/orders
	}
}

// RegisterAnalyticsRoutes registers all analytics-related routes
func RegisterAnalyticsRoutes(router *gin.RouterGroup, handler *AnalyticsHandler) {
	analytics := router.Group("/analytics")
	{
		analytics.GET("/stats", handler.GetSalesStats)           // GET /api/analytics/stats
		analytics.GET("/top-products", handler.GetTopProducts)   // GET /api/analytics/top-products
		analytics.GET("/revenue", handler.GetTotalRevenue)       // GET /api/analytics/revenue
	}
}

// RegisterChatbotRoutes registers chatbot-related routes
func RegisterChatbotRoutes(router *gin.RouterGroup, handler *ChatbotHandler) {
	router.POST("/chat", handler.Chat) // POST /api/chat
}
