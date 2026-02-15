package services

import (
	"errors"
	"strings"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
)

var (
	ErrInvalidProductID = errors.New("invalid product ID: must be non-empty")
	ErrInvalidSearchQuery = errors.New("invalid search query")
)

// ProductService handles product-related business logic
type ProductService struct {
	store *store.Store
}

// NewProductService creates a new ProductService
func NewProductService(store *store.Store) *ProductService {
	return &ProductService{
		store: store,
	}
}

// GetProduct retrieves a product by ID with validation
func (s *ProductService) GetProduct(id string) (*models.Product, error) {
	// Validate input
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidProductID
	}

	// Retrieve product from store
	product, err := s.store.GetProduct(id)
	if err != nil {
		return nil, err
	}

	return product, nil
}

// ListProducts returns all products
func (s *ProductService) ListProducts() []*models.Product {
	return s.store.ListProducts()
}

// SearchProducts searches for products by name, description, or category
func (s *ProductService) SearchProducts(query string) []*models.Product {
	// Trim whitespace from query
	query = strings.TrimSpace(query)
	
	// If query is empty, return empty results
	if query == "" {
		return []*models.Product{}
	}

	return s.store.SearchProducts(query)
}
