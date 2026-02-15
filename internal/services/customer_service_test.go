package services

import (
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/stretchr/testify/assert"
)

func TestCustomerService_GetCustomer(t *testing.T) {
	s := store.NewStore()
	service := NewCustomerService(s)

	t.Run("valid customer ID returns customer", func(t *testing.T) {
		customer, err := service.GetCustomer("cust-1")
		assert.NoError(t, err)
		assert.NotNil(t, customer)
		assert.Equal(t, "cust-1", customer.ID)
		assert.Equal(t, "John Doe", customer.Name)
	})

	t.Run("invalid customer ID returns error", func(t *testing.T) {
		customer, err := service.GetCustomer("invalid-id")
		assert.Error(t, err)
		assert.Nil(t, customer)
		assert.Equal(t, store.ErrCustomerNotFound, err)
	})

	t.Run("empty customer ID returns validation error", func(t *testing.T) {
		customer, err := service.GetCustomer("")
		assert.Error(t, err)
		assert.Nil(t, customer)
		assert.Equal(t, ErrInvalidCustomerID, err)
	})

	t.Run("whitespace-only customer ID returns validation error", func(t *testing.T) {
		customer, err := service.GetCustomer("   ")
		assert.Error(t, err)
		assert.Nil(t, customer)
		assert.Equal(t, ErrInvalidCustomerID, err)
	})
}

func TestCustomerService_ListCustomers(t *testing.T) {
	s := store.NewStore()
	service := NewCustomerService(s)

	t.Run("returns all customers", func(t *testing.T) {
		customers := service.ListCustomers()
		assert.NotNil(t, customers)
		assert.GreaterOrEqual(t, len(customers), 5, "should have at least 5 sample customers")
	})

	t.Run("returns non-nil slice even if empty", func(t *testing.T) {
		// Create empty store
		emptyStore := &store.Store{}
		emptyService := NewCustomerService(emptyStore)
		customers := emptyService.ListCustomers()
		assert.NotNil(t, customers)
	})
}

func TestCustomerService_SearchCustomers(t *testing.T) {
	s := store.NewStore()
	service := NewCustomerService(s)

	t.Run("search by name returns matching customers", func(t *testing.T) {
		customers := service.SearchCustomers("John")
		assert.NotEmpty(t, customers)
		assert.GreaterOrEqual(t, len(customers), 1)
		// Should find John Doe and Bob Johnson
	})

	t.Run("search by email returns matching customers", func(t *testing.T) {
		customers := service.SearchCustomers("john@example.com")
		assert.NotEmpty(t, customers)
		assert.Equal(t, 1, len(customers))
		assert.Equal(t, "john@example.com", customers[0].Email)
	})

	t.Run("search by phone returns matching customers", func(t *testing.T) {
		customers := service.SearchCustomers("555-0101")
		assert.NotEmpty(t, customers)
		assert.Equal(t, 1, len(customers))
	})

	t.Run("case-insensitive search", func(t *testing.T) {
		customersLower := service.SearchCustomers("john")
		customersUpper := service.SearchCustomers("JOHN")
		customersMixed := service.SearchCustomers("JoHn")
		
		assert.Equal(t, len(customersLower), len(customersUpper))
		assert.Equal(t, len(customersLower), len(customersMixed))
		assert.NotEmpty(t, customersLower)
	})

	t.Run("empty query returns empty results", func(t *testing.T) {
		customers := service.SearchCustomers("")
		assert.NotNil(t, customers)
		assert.Empty(t, customers)
	})

	t.Run("whitespace-only query returns empty results", func(t *testing.T) {
		customers := service.SearchCustomers("   ")
		assert.NotNil(t, customers)
		assert.Empty(t, customers)
	})

	t.Run("no matches returns empty slice", func(t *testing.T) {
		customers := service.SearchCustomers("nonexistent-customer-xyz")
		assert.NotNil(t, customers)
		assert.Empty(t, customers)
	})

	t.Run("partial match returns results", func(t *testing.T) {
		customers := service.SearchCustomers("Doe")
		assert.NotEmpty(t, customers)
		assert.GreaterOrEqual(t, len(customers), 1)
	})
}
