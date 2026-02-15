package services

import (
	"errors"
	"strings"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
)

var (
	ErrInvalidCustomerID = errors.New("invalid customer ID: must be non-empty")
)

// CustomerService handles customer-related business logic
type CustomerService struct {
	store *store.Store
}

// NewCustomerService creates a new CustomerService
func NewCustomerService(store *store.Store) *CustomerService {
	return &CustomerService{
		store: store,
	}
}

// GetCustomer retrieves a customer by ID with validation
func (s *CustomerService) GetCustomer(id string) (*models.Customer, error) {
	// Validate input
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidCustomerID
	}

	// Retrieve customer from store
	customer, err := s.store.GetCustomer(id)
	if err != nil {
		return nil, err
	}

	return customer, nil
}

// ListCustomers returns all customers
func (s *CustomerService) ListCustomers() []*models.Customer {
	return s.store.ListCustomers()
}

// SearchCustomers searches for customers by name, email, or phone
func (s *CustomerService) SearchCustomers(query string) []*models.Customer {
	// Trim whitespace from query
	query = strings.TrimSpace(query)
	
	// If query is empty, return empty results
	if query == "" {
		return []*models.Customer{}
	}

	return s.store.SearchCustomers(query)
}
