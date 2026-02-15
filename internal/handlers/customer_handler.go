package handlers

import (
	"net/http"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/gin-gonic/gin"
)

// CustomerHandler handles HTTP requests for customer operations
type CustomerHandler struct {
	service *services.CustomerService
}

// NewCustomerHandler creates a new CustomerHandler
func NewCustomerHandler(service *services.CustomerService) *CustomerHandler {
	return &CustomerHandler{
		service: service,
	}
}

// ListCustomers handles GET /api/customers - list all customers
func (h *CustomerHandler) ListCustomers(c *gin.Context) {
	customers := h.service.ListCustomers()
	c.JSON(http.StatusOK, customers)
}

// GetCustomer handles GET /api/customers/:id - get customer by ID
func (h *CustomerHandler) GetCustomer(c *gin.Context) {
	id := c.Param("id")

	customer, err := h.service.GetCustomer(id)
	if err != nil {
		// Check if it's a validation error or not found error
		if err == services.ErrInvalidCustomerID {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Invalid customer ID",
				Details: []string{err.Error()},
			})
			return
		}
		
		// Customer not found
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Customer not found",
			Details: []string{err.Error()},
		})
		return
	}

	c.JSON(http.StatusOK, customer)
}

// SearchCustomers handles GET /api/customers/search?q=query - search customers
func (h *CustomerHandler) SearchCustomers(c *gin.Context) {
	query := c.Query("q")

	// If no query parameter provided, return bad request
	if query == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Missing search query",
			Details: []string{"query parameter 'q' is required"},
		})
		return
	}

	customers := h.service.SearchCustomers(query)
	c.JSON(http.StatusOK, customers)
}
