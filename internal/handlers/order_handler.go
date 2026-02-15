package handlers

import (
	"net/http"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/gin-gonic/gin"
)

// CreateOrderRequest represents the request body for creating an order
type CreateOrderRequest struct {
	CustomerID string             `json:"customer_id" binding:"required"`
	Items      []models.OrderItem `json:"items" binding:"required,min=1,dive"`
}

// OrderHandler handles HTTP requests for order operations
type OrderHandler struct {
	service *services.OrderService
}

// NewOrderHandler creates a new OrderHandler
func NewOrderHandler(service *services.OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

// CreateOrder handles POST /api/orders - create a new order
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest

	// Bind and validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request body",
			Details: []string{err.Error()},
		})
		return
	}

	// Create order through service
	order, err := h.service.CreateOrder(req.CustomerID, req.Items)
	if err != nil {
		// Check error type and return appropriate status code
		switch err {
		case services.ErrInvalidCustomerID, services.ErrInvalidItems, services.ErrInvalidQuantity:
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Invalid order data",
				Details: []string{err.Error()},
			})
		default:
			// Could be customer not found, product not found, or insufficient stock
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Order creation failed",
				Details: []string{err.Error()},
			})
		}
		return
	}

	// Return created order with 201 status
	c.JSON(http.StatusCreated, order)
}

// ListOrders handles GET /api/orders - list all orders
func (h *OrderHandler) ListOrders(c *gin.Context) {
	orders := h.service.ListOrders()
	c.JSON(http.StatusOK, orders)
}

// GetOrder handles GET /api/orders/:id - get order by ID
func (h *OrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")

	order, err := h.service.GetOrder(id)
	if err != nil {
		// Check if it's a validation error or not found error
		if err == services.ErrInvalidOrderID {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Invalid order ID",
				Details: []string{err.Error()},
			})
			return
		}

		// Order not found
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Order not found",
			Details: []string{err.Error()},
		})
		return
	}

	c.JSON(http.StatusOK, order)
}

// GetCustomerOrders handles GET /api/customers/:id/orders - get customer's orders
func (h *OrderHandler) GetCustomerOrders(c *gin.Context) {
	customerID := c.Param("id")

	orders, err := h.service.GetCustomerOrders(customerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid customer ID",
			Details: []string{err.Error()},
		})
		return
	}

	c.JSON(http.StatusOK, orders)
}
