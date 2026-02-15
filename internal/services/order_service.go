package services

import (
	"errors"
	"strings"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
)

var (
	ErrInvalidOrderID  = errors.New("invalid order ID: must be non-empty")
	ErrInvalidItems    = errors.New("invalid items: must have at least one item")
	ErrInvalidQuantity = errors.New("invalid quantity: must be greater than 0")
)

// OrderService handles order-related business logic
type OrderService struct {
	store *store.Store
}

// NewOrderService creates a new OrderService
func NewOrderService(store *store.Store) *OrderService {
	return &OrderService{
		store: store,
	}
}

// CreateOrder creates a new order with validation
// Validates: customer exists, products exist, sufficient stock
// Updates stock quantities upon successful order creation
func (s *OrderService) CreateOrder(customerID string, items []models.OrderItem) (*models.Order, error) {
	// Validate customer ID
	if strings.TrimSpace(customerID) == "" {
		return nil, ErrInvalidCustomerID
	}

	// Validate items
	if len(items) == 0 {
		return nil, ErrInvalidItems
	}

	// Validate each item
	for _, item := range items {
		if strings.TrimSpace(item.ProductID) == "" {
			return nil, errors.New("invalid product ID: must be non-empty")
		}
		if item.Quantity <= 0 {
			return nil, ErrInvalidQuantity
		}
	}

	// Delegate to store which handles:
	// - Customer existence validation
	// - Product existence validation
	// - Stock availability validation
	// - Stock quantity updates
	// - Order creation
	order, err := s.store.CreateOrder(customerID, items)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// GetOrder retrieves an order by ID with validation
func (s *OrderService) GetOrder(id string) (*models.Order, error) {
	// Validate input
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidOrderID
	}

	// Retrieve order from store
	order, err := s.store.GetOrder(id)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// ListOrders returns all orders
func (s *OrderService) ListOrders() []*models.Order {
	return s.store.ListOrders()
}

// GetCustomerOrders returns all orders for a specific customer
func (s *OrderService) GetCustomerOrders(customerID string) ([]*models.Order, error) {
	// Validate customer ID
	if strings.TrimSpace(customerID) == "" {
		return nil, ErrInvalidCustomerID
	}

	// Note: We don't validate if customer exists here, as it's valid to query
	// orders for a customer that might not exist (returns empty list)
	return s.store.GetCustomerOrders(customerID), nil
}
