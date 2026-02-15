package store

import (
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestNewStore_InitializesWithSampleData(t *testing.T) {
	store := NewStore()

	// Verify at least 5 products
	products := store.ListProducts()
	assert.GreaterOrEqual(t, len(products), 5, "Store should have at least 5 products")
	
	// Verify products have valid data
	for _, product := range products {
		assert.NotEmpty(t, product.ID, "Product should have an ID")
		assert.NotEmpty(t, product.Name, "Product should have a name")
		assert.Greater(t, product.Price, 0.0, "Product price should be positive")
		assert.GreaterOrEqual(t, product.Stock, 0, "Product stock should be non-negative")
	}

	// Verify at least 5 customers
	customers := store.ListCustomers()
	assert.GreaterOrEqual(t, len(customers), 5, "Store should have at least 5 customers")
	
	// Verify customers have valid data
	for _, customer := range customers {
		assert.NotEmpty(t, customer.ID, "Customer should have an ID")
		assert.NotEmpty(t, customer.Name, "Customer should have a name")
		assert.NotEmpty(t, customer.Email, "Customer should have an email")
	}

	// Verify at least 3 orders
	orders := store.ListOrders()
	assert.GreaterOrEqual(t, len(orders), 3, "Store should have at least 3 orders")
	
	// Verify orders have valid data
	for _, order := range orders {
		assert.NotEmpty(t, order.ID, "Order should have an ID")
		assert.NotEmpty(t, order.CustomerID, "Order should have a customer ID")
		assert.Greater(t, len(order.Items), 0, "Order should have at least one item")
		assert.Greater(t, order.Total, 0.0, "Order total should be positive")
		
		// Verify customer exists
		customer, err := store.GetCustomer(order.CustomerID)
		assert.NoError(t, err, "Order customer should exist in store")
		assert.NotNil(t, customer)
		
		// Verify all products in order exist
		for _, item := range order.Items {
			product, err := store.GetProduct(item.ProductID)
			assert.NoError(t, err, "Order product should exist in store")
			assert.NotNil(t, product)
			assert.Greater(t, item.Quantity, 0, "Order item quantity should be positive")
		}
	}
}

func TestGetProduct_ValidID(t *testing.T) {
	store := NewStore()

	product, err := store.GetProduct("prod-1")
	assert.NoError(t, err)
	assert.NotNil(t, product)
	assert.Equal(t, "prod-1", product.ID)
	assert.Equal(t, "Laptop", product.Name)
}

func TestGetProduct_InvalidID(t *testing.T) {
	store := NewStore()

	product, err := store.GetProduct("invalid-id")
	assert.Error(t, err)
	assert.Nil(t, product)
	assert.Equal(t, ErrProductNotFound, err)
}

func TestSearchProducts_MatchingResults(t *testing.T) {
	store := NewStore()

	// Search by name
	results := store.SearchProducts("laptop")
	assert.Greater(t, len(results), 0)
	assert.Contains(t, results[0].Name, "Laptop")

	// Search by category
	results = store.SearchProducts("electronics")
	assert.Greater(t, len(results), 0)
	for _, product := range results {
		assert.Equal(t, "Electronics", product.Category)
	}
}

func TestSearchProducts_NoMatches(t *testing.T) {
	store := NewStore()

	results := store.SearchProducts("nonexistent")
	assert.Equal(t, 0, len(results))
}

func TestGetCustomer_ValidID(t *testing.T) {
	store := NewStore()

	customer, err := store.GetCustomer("cust-1")
	assert.NoError(t, err)
	assert.NotNil(t, customer)
	assert.Equal(t, "cust-1", customer.ID)
	assert.Equal(t, "John Doe", customer.Name)
}

func TestGetCustomer_InvalidID(t *testing.T) {
	store := NewStore()

	customer, err := store.GetCustomer("invalid-id")
	assert.Error(t, err)
	assert.Nil(t, customer)
	assert.Equal(t, ErrCustomerNotFound, err)
}

func TestSearchCustomers_MatchingResults(t *testing.T) {
	store := NewStore()

	// Search by name
	results := store.SearchCustomers("john")
	assert.Greater(t, len(results), 0)
	assert.Contains(t, results[0].Name, "John")

	// Search by email
	results = store.SearchCustomers("jane@example.com")
	assert.Greater(t, len(results), 0)
	assert.Equal(t, "jane@example.com", results[0].Email)
}

func TestCreateOrder_ValidOrder(t *testing.T) {
	store := NewStore()

	// Get initial stock
	product, _ := store.GetProduct("prod-1")
	initialStock := product.Stock

	items := []models.OrderItem{
		{ProductID: "prod-1", Quantity: 2},
	}

	order, err := store.CreateOrder("cust-1", items)
	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.NotEmpty(t, order.ID)
	assert.Equal(t, "cust-1", order.CustomerID)
	assert.Equal(t, 1, len(order.Items))
	assert.Greater(t, order.Total, 0.0)

	// Verify stock was updated
	product, _ = store.GetProduct("prod-1")
	assert.Equal(t, initialStock-2, product.Stock)
}

func TestCreateOrder_InvalidCustomer(t *testing.T) {
	store := NewStore()

	items := []models.OrderItem{
		{ProductID: "prod-1", Quantity: 1},
	}

	order, err := store.CreateOrder("invalid-customer", items)
	assert.Error(t, err)
	assert.Nil(t, order)
	assert.Equal(t, ErrCustomerNotFound, err)
}

func TestCreateOrder_InvalidProduct(t *testing.T) {
	store := NewStore()

	items := []models.OrderItem{
		{ProductID: "invalid-product", Quantity: 1},
	}

	order, err := store.CreateOrder("cust-1", items)
	assert.Error(t, err)
	assert.Nil(t, order)
	assert.Contains(t, err.Error(), "not found")
}

func TestCreateOrder_InsufficientStock(t *testing.T) {
	store := NewStore()

	items := []models.OrderItem{
		{ProductID: "prod-1", Quantity: 10000}, // Exceeds available stock
	}

	order, err := store.CreateOrder("cust-1", items)
	assert.Error(t, err)
	assert.Nil(t, order)
	assert.ErrorIs(t, err, ErrInsufficientStock)
}

func TestGetOrder_ValidID(t *testing.T) {
	store := NewStore()

	order, err := store.GetOrder("order-1")
	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, "order-1", order.ID)
}

func TestGetOrder_InvalidID(t *testing.T) {
	store := NewStore()

	order, err := store.GetOrder("invalid-id")
	assert.Error(t, err)
	assert.Nil(t, order)
	assert.Equal(t, ErrOrderNotFound, err)
}

func TestGetCustomerOrders(t *testing.T) {
	store := NewStore()

	orders := store.GetCustomerOrders("cust-1")
	assert.Greater(t, len(orders), 0)
	for _, order := range orders {
		assert.Equal(t, "cust-1", order.CustomerID)
	}

	// Test customer with no orders
	orders = store.GetCustomerOrders("cust-5")
	assert.Equal(t, 0, len(orders))
}

func TestGetSalesStats(t *testing.T) {
	store := NewStore()

	stats := store.GetSalesStats()
	assert.NotNil(t, stats)
	assert.GreaterOrEqual(t, stats.TotalOrders, 3)
	assert.Greater(t, stats.TotalRevenue, 0.0)
	assert.Greater(t, stats.AverageOrderValue, 0.0)
	assert.Equal(t, stats.TotalRevenue/float64(stats.TotalOrders), stats.AverageOrderValue)
}

func TestGetTopProducts(t *testing.T) {
	store := NewStore()

	topProducts := store.GetTopProducts(5)
	assert.NotNil(t, topProducts)
	assert.Greater(t, len(topProducts), 0)

	// Verify products are sorted by quantity sold (descending)
	for i := 0; i < len(topProducts)-1; i++ {
		assert.GreaterOrEqual(t, topProducts[i].TotalQuantitySold, topProducts[i+1].TotalQuantitySold)
	}
}

func TestGetTopProducts_WithLimit(t *testing.T) {
	store := NewStore()

	topProducts := store.GetTopProducts(2)
	assert.LessOrEqual(t, len(topProducts), 2)
}

func TestThreadSafety_ConcurrentReads(t *testing.T) {
	store := NewStore()

	// Perform concurrent reads
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			_ = store.ListProducts()
			_ = store.ListCustomers()
			_ = store.ListOrders()
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestThreadSafety_ConcurrentWrites(t *testing.T) {
	store := NewStore()

	// Perform concurrent order creations
	done := make(chan bool)
	errors := make(chan error, 5)

	for i := 0; i < 5; i++ {
		go func() {
			items := []models.OrderItem{
				{ProductID: "prod-5", Quantity: 1},
			}
			_, err := store.CreateOrder("cust-1", items)
			if err != nil {
				errors <- err
			}
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 5; i++ {
		<-done
	}
	close(errors)

	// All operations should succeed (prod-5 has 500 stock initially)
	for err := range errors {
		t.Errorf("Unexpected error during concurrent writes: %v", err)
	}
}

// Concurrent Access Unit Tests

// TestConcurrentProductReads tests that multiple goroutines can safely read products concurrently
func TestConcurrentProductReads(t *testing.T) {
	store := NewStore()
	const numGoroutines = 50
	const numReadsPerGoroutine = 100

	done := make(chan bool, numGoroutines)
	errors := make(chan error, numGoroutines*numReadsPerGoroutine)

	// Launch multiple goroutines that read products concurrently
	for i := 0; i < numGoroutines; i++ {
		go func() {
			for j := 0; j < numReadsPerGoroutine; j++ {
				// Test GetProduct
				product, err := store.GetProduct("prod-1")
				if err != nil {
					errors <- err
					continue
				}
				if product.ID != "prod-1" {
					errors <- assert.AnError
					continue
				}

				// Test ListProducts
				products := store.ListProducts()
				if len(products) < 5 {
					errors <- assert.AnError
					continue
				}

				// Test SearchProducts
				results := store.SearchProducts("laptop")
				if len(results) == 0 {
					errors <- assert.AnError
					continue
				}
			}
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
	close(errors)

	// Verify no errors occurred
	errorCount := 0
	for err := range errors {
		t.Errorf("Error during concurrent product reads: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "No errors should occur during concurrent reads")
}

// TestConcurrentOrderCreationsSameProduct tests that concurrent order creations for the same product
// correctly update stock without race conditions
func TestConcurrentOrderCreationsSameProduct(t *testing.T) {
	store := NewStore()
	
	// Get initial stock for prod-5 (USB-C Cable, should have high stock)
	initialProduct, err := store.GetProduct("prod-5")
	assert.NoError(t, err)
	initialStock := initialProduct.Stock

	const numOrders = 20
	const quantityPerOrder = 5
	expectedFinalStock := initialStock - (numOrders * quantityPerOrder)

	// Ensure we have enough stock
	if initialStock < numOrders*quantityPerOrder {
		t.Skipf("Insufficient initial stock (%d) for test, need at least %d", initialStock, numOrders*quantityPerOrder)
	}

	done := make(chan bool, numOrders)
	errors := make(chan error, numOrders)
	successfulOrders := make(chan *models.Order, numOrders)

	// Launch concurrent order creations for the same product
	for i := 0; i < numOrders; i++ {
		go func(orderNum int) {
			items := []models.OrderItem{
				{ProductID: "prod-5", Quantity: quantityPerOrder},
			}
			// Alternate between different customers
			customerID := "cust-1"
			if orderNum%2 == 0 {
				customerID = "cust-2"
			}
			
			order, err := store.CreateOrder(customerID, items)
			if err != nil {
				errors <- err
			} else {
				successfulOrders <- order
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numOrders; i++ {
		<-done
	}
	close(errors)
	close(successfulOrders)

	// Verify no errors occurred
	errorCount := 0
	for err := range errors {
		t.Errorf("Error during concurrent order creation: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "All concurrent orders should succeed")

	// Verify all orders were created successfully
	orderCount := 0
	for range successfulOrders {
		orderCount++
	}
	assert.Equal(t, numOrders, orderCount, "All orders should be created")

	// Verify final stock is correct
	finalProduct, err := store.GetProduct("prod-5")
	assert.NoError(t, err)
	assert.Equal(t, expectedFinalStock, finalProduct.Stock, 
		"Stock should be decremented correctly: initial=%d, expected=%d, actual=%d", 
		initialStock, expectedFinalStock, finalProduct.Stock)
}

// TestConcurrentCustomerReadsAndOrderWrites tests that reading customers while creating orders
// doesn't cause race conditions
func TestConcurrentCustomerReadsAndOrderWrites(t *testing.T) {
	store := NewStore()
	const numReaders = 25
	const numWriters = 25
	const readsPerGoroutine = 50

	done := make(chan bool, numReaders+numWriters)
	errors := make(chan error, (numReaders*readsPerGoroutine)+numWriters)

	// Launch reader goroutines that read customer data
	for i := 0; i < numReaders; i++ {
		go func() {
			for j := 0; j < readsPerGoroutine; j++ {
				// Read customer
				customer, err := store.GetCustomer("cust-1")
				if err != nil {
					errors <- err
					continue
				}
				if customer.ID != "cust-1" {
					errors <- assert.AnError
					continue
				}

				// List all customers
				customers := store.ListCustomers()
				if len(customers) < 5 {
					errors <- assert.AnError
					continue
				}

				// Search customers
				results := store.SearchCustomers("john")
				if len(results) == 0 {
					errors <- assert.AnError
					continue
				}

				// Get customer orders
				orders := store.GetCustomerOrders("cust-1")
				if orders == nil {
					errors <- assert.AnError
					continue
				}
			}
			done <- true
		}()
	}

	// Launch writer goroutines that create orders
	for i := 0; i < numWriters; i++ {
		go func(writerNum int) {
			items := []models.OrderItem{
				{ProductID: "prod-5", Quantity: 1},
			}
			// Alternate between customers
			customerID := "cust-1"
			if writerNum%3 == 0 {
				customerID = "cust-2"
			} else if writerNum%3 == 1 {
				customerID = "cust-3"
			}
			
			_, err := store.CreateOrder(customerID, items)
			if err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numReaders+numWriters; i++ {
		<-done
	}
	close(errors)

	// Verify no errors occurred
	errorCount := 0
	for err := range errors {
		t.Errorf("Error during concurrent reads and writes: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "No errors should occur during concurrent customer reads and order writes")
}

// TestConcurrentMixedOperations tests a realistic scenario with mixed read and write operations
func TestConcurrentMixedOperations(t *testing.T) {
	store := NewStore()
	const numGoroutines = 30
	const operationsPerGoroutine = 20

	done := make(chan bool, numGoroutines)
	errors := make(chan error, numGoroutines*operationsPerGoroutine)

	// Launch goroutines that perform mixed operations
	for i := 0; i < numGoroutines; i++ {
		go func(goroutineNum int) {
			for j := 0; j < operationsPerGoroutine; j++ {
				switch j % 5 {
				case 0:
					// Read products
					products := store.ListProducts()
					if len(products) < 5 {
						errors <- assert.AnError
					}
				case 1:
					// Read customers
					customers := store.ListCustomers()
					if len(customers) < 5 {
						errors <- assert.AnError
					}
				case 2:
					// Read orders
					orders := store.ListOrders()
					if orders == nil {
						errors <- assert.AnError
					}
				case 3:
					// Search products
					results := store.SearchProducts("electronics")
					if results == nil {
						errors <- assert.AnError
					}
				case 4:
					// Create order (write operation)
					items := []models.OrderItem{
						{ProductID: "prod-5", Quantity: 1},
					}
					customerID := "cust-1"
					if goroutineNum%2 == 0 {
						customerID = "cust-2"
					}
					_, err := store.CreateOrder(customerID, items)
					if err != nil {
						// Only report non-stock errors
						if !assert.ErrorIs(t, err, ErrInsufficientStock) {
							errors <- err
						}
					}
				}
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
	close(errors)

	// Verify minimal errors occurred (some stock errors are expected)
	errorCount := 0
	for err := range errors {
		t.Logf("Error during mixed operations: %v", err)
		errorCount++
	}
	// Allow some errors but not too many
	assert.Less(t, errorCount, numGoroutines, "Should have minimal errors during mixed operations")
}

// TestConcurrentOrderCreationsMultipleProducts tests concurrent orders with different products
func TestConcurrentOrderCreationsMultipleProducts(t *testing.T) {
	store := NewStore()
	
	// Get initial stocks
	prod1, _ := store.GetProduct("prod-1")
	prod2, _ := store.GetProduct("prod-2")
	prod3, _ := store.GetProduct("prod-3")
	initialStock1 := prod1.Stock
	initialStock2 := prod2.Stock
	initialStock3 := prod3.Stock

	const numOrders = 15
	done := make(chan bool, numOrders)
	errors := make(chan error, numOrders)

	// Create orders with different product combinations
	for i := 0; i < numOrders; i++ {
		go func(orderNum int) {
			var items []models.OrderItem
			switch orderNum % 3 {
			case 0:
				items = []models.OrderItem{{ProductID: "prod-1", Quantity: 1}}
			case 1:
				items = []models.OrderItem{{ProductID: "prod-2", Quantity: 1}}
			case 2:
				items = []models.OrderItem{{ProductID: "prod-3", Quantity: 1}}
			}
			
			customerID := "cust-1"
			if orderNum%2 == 0 {
				customerID = "cust-2"
			}
			
			_, err := store.CreateOrder(customerID, items)
			if err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < numOrders; i++ {
		<-done
	}
	close(errors)

	// Verify no errors
	errorCount := 0
	for err := range errors {
		t.Errorf("Error during concurrent multi-product orders: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "All orders should succeed")

	// Verify each product's stock decreased by the correct amount
	finalProd1, _ := store.GetProduct("prod-1")
	finalProd2, _ := store.GetProduct("prod-2")
	finalProd3, _ := store.GetProduct("prod-3")

	assert.Equal(t, initialStock1-5, finalProd1.Stock, "Product 1 stock should decrease by 5")
	assert.Equal(t, initialStock2-5, finalProd2.Stock, "Product 2 stock should decrease by 5")
	assert.Equal(t, initialStock3-5, finalProd3.Stock, "Product 3 stock should decrease by 5")
}
