package services

import (
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/stretchr/testify/assert"
)

func TestCreateOrder_ValidOrder(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Create a valid order
	order, err := service.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "prod-1", Quantity: 1},
	})

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.NotEmpty(t, order.ID)
	assert.Equal(t, "cust-1", order.CustomerID)
	assert.Equal(t, 1, len(order.Items))
	assert.Equal(t, "prod-1", order.Items[0].ProductID)
	assert.Equal(t, 1, order.Items[0].Quantity)
	assert.Greater(t, order.Total, 0.0)
	assert.Equal(t, "pending", order.Status)
}

func TestCreateOrder_MultipleItems(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Create order with multiple items
	order, err := service.CreateOrder("cust-2", []models.OrderItem{
		{ProductID: "prod-2", Quantity: 2},
		{ProductID: "prod-3", Quantity: 1},
	})

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, 2, len(order.Items))
	assert.Greater(t, order.Total, 0.0)
}

func TestCreateOrder_InvalidCustomerID(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Test with empty customer ID
	_, err := service.CreateOrder("", []models.OrderItem{
		{ProductID: "prod-1", Quantity: 1},
	})
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCustomerID, err)

	// Test with whitespace-only customer ID
	_, err = service.CreateOrder("   ", []models.OrderItem{
		{ProductID: "prod-1", Quantity: 1},
	})
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCustomerID, err)
}

func TestCreateOrder_NonExistentCustomer(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Test with non-existent customer
	_, err := service.CreateOrder("invalid-customer", []models.OrderItem{
		{ProductID: "prod-1", Quantity: 1},
	})
	assert.Error(t, err)
	assert.Equal(t, store.ErrCustomerNotFound, err)
}

func TestCreateOrder_InvalidProductID(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Test with non-existent product
	_, err := service.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "invalid-product", Quantity: 1},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestCreateOrder_EmptyItems(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Test with empty items
	_, err := service.CreateOrder("cust-1", []models.OrderItem{})
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidItems, err)
}

func TestCreateOrder_InvalidQuantity(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Test with zero quantity
	_, err := service.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "prod-1", Quantity: 0},
	})
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidQuantity, err)

	// Test with negative quantity
	_, err = service.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "prod-1", Quantity: -1},
	})
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidQuantity, err)
}

func TestCreateOrder_InsufficientStock(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Try to order more than available stock
	// prod-1 (Laptop) has 50 in stock initially, minus 1 from sample order = 49
	_, err := service.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "prod-1", Quantity: 1000},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient stock")
}

func TestCreateOrder_UpdatesStock(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Get initial stock
	product, _ := st.GetProduct("prod-2")
	initialStock := product.Stock

	// Create order
	_, err := service.CreateOrder("cust-1", []models.OrderItem{
		{ProductID: "prod-2", Quantity: 5},
	})
	assert.NoError(t, err)

	// Verify stock was updated
	product, _ = st.GetProduct("prod-2")
	assert.Equal(t, initialStock-5, product.Stock)
}

func TestGetOrder_ValidID(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Get an existing order from sample data
	order, err := service.GetOrder("order-1")

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, "order-1", order.ID)
	assert.Equal(t, "cust-1", order.CustomerID)
	assert.NotEmpty(t, order.Items)
}

func TestGetOrder_InvalidID(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Test with empty ID
	_, err := service.GetOrder("")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidOrderID, err)

	// Test with whitespace-only ID
	_, err = service.GetOrder("   ")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidOrderID, err)
}

func TestGetOrder_NonExistentID(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Test with non-existent order
	_, err := service.GetOrder("invalid-order")
	assert.Error(t, err)
	assert.Equal(t, store.ErrOrderNotFound, err)
}

func TestListOrders(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// List all orders
	orders := service.ListOrders()

	assert.NotNil(t, orders)
	// Should have at least 3 sample orders
	assert.GreaterOrEqual(t, len(orders), 3)
}

func TestGetCustomerOrders_ValidCustomer(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Get orders for customer-1 (has order-1 in sample data)
	orders, err := service.GetCustomerOrders("cust-1")

	assert.NoError(t, err)
	assert.NotNil(t, orders)
	assert.GreaterOrEqual(t, len(orders), 1)
	
	// Verify all orders belong to the customer
	for _, order := range orders {
		assert.Equal(t, "cust-1", order.CustomerID)
	}
}

func TestGetCustomerOrders_InvalidCustomerID(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Test with empty customer ID
	_, err := service.GetCustomerOrders("")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCustomerID, err)

	// Test with whitespace-only customer ID
	_, err = service.GetCustomerOrders("   ")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCustomerID, err)
}

func TestGetCustomerOrders_NoOrders(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Get orders for customer with no orders (cust-4 has no orders in sample data)
	orders, err := service.GetCustomerOrders("cust-4")

	assert.NoError(t, err)
	assert.NotNil(t, orders)
	assert.Equal(t, 0, len(orders))
}

func TestGetCustomerOrders_NonExistentCustomer(t *testing.T) {
	st := store.NewStore()
	service := NewOrderService(st)

	// Get orders for non-existent customer (should return empty list, not error)
	orders, err := service.GetCustomerOrders("invalid-customer")

	assert.NoError(t, err)
	assert.NotNil(t, orders)
	assert.Equal(t, 0, len(orders))
}
