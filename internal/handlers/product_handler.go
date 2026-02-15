package handlers

import (
	"net/http"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/gin-gonic/gin"
)

// ProductHandler handles HTTP requests for product operations
type ProductHandler struct {
	service *services.ProductService
}

// NewProductHandler creates a new ProductHandler
func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

// ListProducts handles GET /api/products - list all products
func (h *ProductHandler) ListProducts(c *gin.Context) {
	products := h.service.ListProducts()
	c.JSON(http.StatusOK, products)
}

// GetProduct handles GET /api/products/:id - get product by ID
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")

	product, err := h.service.GetProduct(id)
	if err != nil {
		// Check if it's a validation error or not found error
		if err == services.ErrInvalidProductID {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Invalid product ID",
				Details: []string{err.Error()},
			})
			return
		}
		
		// Product not found
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Product not found",
			Details: []string{err.Error()},
		})
		return
	}

	c.JSON(http.StatusOK, product)
}

// SearchProducts handles GET /api/products/search?q=query - search products
func (h *ProductHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")

	// If no query parameter provided, return bad request
	if query == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Missing search query",
			Details: []string{"query parameter 'q' is required"},
		})
		return
	}

	products := h.service.SearchProducts(query)
	c.JSON(http.StatusOK, products)
}
