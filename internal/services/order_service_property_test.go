package services

import (
	"strings"
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// TestProperty_ValidOrderCreationGeneratesUniqueID tests Property 7: Valid Order Creation Generates Unique ID
// **Validates: Requirements 3.2**
//
// For any valid order creation request (valid customer ID, valid product IDs, sufficient stock),
// the created order should have a unique order ID that differs from all existing order IDs.
func TestProperty_ValidOrderCreationGeneratesUniqueID(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("valid order creation generates unique ID",
		prop.ForAll(
			func(numOrders int) bool {
				// Create a fresh store with sample data
				st := store.NewStore()
				service := NewOrderService(st)

				// Track all order IDs we've created
				orderIDs := make(map[string]bool)

				// Get initial orders from sample data
				initialOrders := service.ListOrders()
				for _, order := range initialOrders {
					orderIDs[order.ID] = true
				}

				// Create multiple orders and verify each has a unique ID
				for i := 0; i < numOrders; i++ {
					// Use valid customer and product from sample data
					// prod-2 (Wireless Mouse) has 200 stock initially minus 1 from sample = 199
					order, err := service.CreateOrder("cust-1", []models.OrderItem{
						{ProductID: "prod-2", Quantity: 1},
					})

					// Should not return an error
					if err != nil {
						return false
					}

					// Should have a non-empty ID
					if order.ID == "" {
						return false
					}

					// Should have a unique ID (not seen before)
					if orderIDs[order.ID] {
						return false
					}

					// Track this ID
					orderIDs[order.ID] = true
				}

				return true
			},
			gen.IntRange(1, 20), // Create between 1 and 20 orders
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_InvalidCustomerOrProductIDReturnsError tests Property 8: Invalid Customer or Product ID in Order Returns Error
// **Validates: Requirements 3.3**
//
// For any order creation request with either an invalid customer ID or any invalid product ID,
// the API should return an error response and not create the order.
func TestProperty_InvalidCustomerOrProductIDReturnsError(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Generator for invalid customer IDs (IDs that don't exist in the store)
	genInvalidCustomerID := gen.OneConstOf(
		"invalid-customer",
		"nonexistent-cust",
		"fake-customer-123",
		"unknown-customer",
	)

	// Generator for invalid product IDs (IDs that don't exist in the store)
	genInvalidProductID := gen.OneConstOf(
		"invalid-product",
		"nonexistent-prod",
		"fake-product-123",
		"unknown-product",
	)

	// Generator for valid customer IDs (from sample data)
	genValidCustomerID := gen.OneConstOf("cust-1", "cust-2", "cust-3", "cust-4", "cust-5")

	// Generator for valid product IDs (from sample data)
	genValidProductID := gen.OneConstOf("prod-1", "prod-2", "prod-3", "prod-4", "prod-5")

	// Property 1: Invalid customer ID with valid product IDs should return error
	properties.Property("invalid customer ID returns error",
		prop.ForAll(
			func(invalidCustomerID string, validProductID string, quantity int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Count orders before attempt
				ordersBefore := len(service.ListOrders())

				// Attempt to create order with invalid customer ID
				order, err := service.CreateOrder(invalidCustomerID, []models.OrderItem{
					{ProductID: validProductID, Quantity: quantity},
				})

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				// Should not create a new order
				ordersAfter := len(service.ListOrders())
				if ordersAfter != ordersBefore {
					return false
				}

				return true
			},
			genInvalidCustomerID,
			genValidProductID,
			gen.IntRange(1, 10), // Valid quantity range
		))

	// Property 2: Valid customer ID with invalid product ID should return error
	properties.Property("invalid product ID returns error",
		prop.ForAll(
			func(validCustomerID string, invalidProductID string, quantity int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Count orders before attempt
				ordersBefore := len(service.ListOrders())

				// Attempt to create order with invalid product ID
				order, err := service.CreateOrder(validCustomerID, []models.OrderItem{
					{ProductID: invalidProductID, Quantity: quantity},
				})

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				// Should not create a new order
				ordersAfter := len(service.ListOrders())
				if ordersAfter != ordersBefore {
					return false
				}

				return true
			},
			genValidCustomerID,
			genInvalidProductID,
			gen.IntRange(1, 10), // Valid quantity range
		))

	// Property 3: Invalid customer ID and invalid product ID should return error
	properties.Property("invalid customer and product IDs return error",
		prop.ForAll(
			func(invalidCustomerID string, invalidProductID string, quantity int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Count orders before attempt
				ordersBefore := len(service.ListOrders())

				// Attempt to create order with both invalid IDs
				order, err := service.CreateOrder(invalidCustomerID, []models.OrderItem{
					{ProductID: invalidProductID, Quantity: quantity},
				})

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				// Should not create a new order
				ordersAfter := len(service.ListOrders())
				if ordersAfter != ordersBefore {
					return false
				}

				return true
			},
			genInvalidCustomerID,
			genInvalidProductID,
			gen.IntRange(1, 10), // Valid quantity range
		))

	// Property 4: Multiple items with at least one invalid product ID should return error
	properties.Property("multiple items with one invalid product ID returns error",
		prop.ForAll(
			func(validCustomerID string, validProductID string, invalidProductID string, quantity int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Count orders before attempt
				ordersBefore := len(service.ListOrders())

				// Attempt to create order with one valid and one invalid product
				order, err := service.CreateOrder(validCustomerID, []models.OrderItem{
					{ProductID: validProductID, Quantity: quantity},
					{ProductID: invalidProductID, Quantity: quantity},
				})

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				// Should not create a new order
				ordersAfter := len(service.ListOrders())
				if ordersAfter != ordersBefore {
					return false
				}

				return true
			},
			genValidCustomerID,
			genValidProductID,
			genInvalidProductID,
			gen.IntRange(1, 10), // Valid quantity range
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_InsufficientStockPreventsOrderCreation tests Property 9: Insufficient Stock Prevents Order Creation
// **Validates: Requirements 3.4**
//
// For any order creation request where the requested quantity exceeds available stock for any product,
// the API should return an error response and not create the order.
func TestProperty_InsufficientStockPreventsOrderCreation(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Generator for valid customer IDs (from sample data)
	genValidCustomerID := gen.OneConstOf("cust-1", "cust-2", "cust-3", "cust-4", "cust-5")

	// Property 1: Single item with quantity exceeding stock should return error
	properties.Property("single item exceeding stock returns error",
		prop.ForAll(
			func(customerID string, excessQuantity int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Get initial stock for prod-3 (Office Chair, stock: 30)
				product, _ := st.GetProduct("prod-3")
				initialStock := product.Stock

				// Count orders before attempt
				ordersBefore := len(service.ListOrders())

				// Attempt to create order with quantity exceeding stock
				quantityToOrder := initialStock + excessQuantity
				order, err := service.CreateOrder(customerID, []models.OrderItem{
					{ProductID: "prod-3", Quantity: quantityToOrder},
				})

				// Should return an error
				if err == nil {
					return false
				}

				// Error should mention insufficient stock
				if !strings.Contains(err.Error(), "insufficient stock") {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				// Should not create a new order
				ordersAfter := len(service.ListOrders())
				if ordersAfter != ordersBefore {
					return false
				}

				// Stock should remain unchanged
				productAfter, _ := st.GetProduct("prod-3")
				if productAfter.Stock != initialStock {
					return false
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1, 100), // Excess quantity from 1 to 100
		))

	// Property 2: Multiple items where one exceeds stock should return error
	properties.Property("multiple items with one exceeding stock returns error",
		prop.ForAll(
			func(customerID string, excessQuantity int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Get initial stock for prod-3 (Office Chair, stock: 30)
				product3, _ := st.GetProduct("prod-3")
				initialStock3 := product3.Stock

				// Get initial stock for prod-2 (Wireless Mouse, stock: 200 - 1 from sample order = 199)
				product2, _ := st.GetProduct("prod-2")
				initialStock2 := product2.Stock

				// Count orders before attempt
				ordersBefore := len(service.ListOrders())

				// Attempt to create order with one valid item and one exceeding stock
				quantityToOrder := initialStock3 + excessQuantity
				order, err := service.CreateOrder(customerID, []models.OrderItem{
					{ProductID: "prod-2", Quantity: 1},                    // Valid quantity
					{ProductID: "prod-3", Quantity: quantityToOrder},      // Exceeds stock
				})

				// Should return an error
				if err == nil {
					return false
				}

				// Error should mention insufficient stock
				if !strings.Contains(err.Error(), "insufficient stock") {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				// Should not create a new order
				ordersAfter := len(service.ListOrders())
				if ordersAfter != ordersBefore {
					return false
				}

				// Stock should remain unchanged for both products
				product2After, _ := st.GetProduct("prod-2")
				product3After, _ := st.GetProduct("prod-3")
				if product2After.Stock != initialStock2 || product3After.Stock != initialStock3 {
					return false
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1, 100), // Excess quantity from 1 to 100
		))

	// Property 3: Order with quantity exactly equal to stock + 1 should fail
	properties.Property("quantity equal to stock plus one returns error",
		prop.ForAll(
			func(customerID string) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Get initial stock for prod-4 (Desk Lamp, stock: 100)
				product, _ := st.GetProduct("prod-4")
				initialStock := product.Stock

				// Count orders before attempt
				ordersBefore := len(service.ListOrders())

				// Attempt to create order with quantity = stock + 1
				order, err := service.CreateOrder(customerID, []models.OrderItem{
					{ProductID: "prod-4", Quantity: initialStock + 1},
				})

				// Should return an error
				if err == nil {
					return false
				}

				// Error should mention insufficient stock
				if !strings.Contains(err.Error(), "insufficient stock") {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				// Should not create a new order
				ordersAfter := len(service.ListOrders())
				if ordersAfter != ordersBefore {
					return false
				}

				// Stock should remain unchanged
				productAfter, _ := st.GetProduct("prod-4")
				if productAfter.Stock != initialStock {
					return false
				}

				return true
			},
			genValidCustomerID,
		))

	// Property 4: Order with very large quantity should fail
	properties.Property("very large quantity returns error",
		prop.ForAll(
			func(customerID string, largeQuantity int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Get initial stock for prod-1 (Laptop, stock: 50)
				product, _ := st.GetProduct("prod-1")
				initialStock := product.Stock

				// Count orders before attempt
				ordersBefore := len(service.ListOrders())

				// Attempt to create order with very large quantity
				order, err := service.CreateOrder(customerID, []models.OrderItem{
					{ProductID: "prod-1", Quantity: largeQuantity},
				})

				// Should return an error
				if err == nil {
					return false
				}

				// Error should mention insufficient stock
				if !strings.Contains(err.Error(), "insufficient stock") {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				// Should not create a new order
				ordersAfter := len(service.ListOrders())
				if ordersAfter != ordersBefore {
					return false
				}

				// Stock should remain unchanged
				productAfter, _ := st.GetProduct("prod-1")
				if productAfter.Stock != initialStock {
					return false
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1000, 10000), // Very large quantities
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_OrderCreationUpdatesStock tests Property 12: Order Creation Updates Stock
// **Validates: Requirements 3.8**
//
// For any successful order creation, the stock quantity for each ordered product
// should decrease by exactly the ordered quantity.
func TestProperty_OrderCreationUpdatesStock(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Generator for valid customer IDs (from sample data)
	genValidCustomerID := gen.OneConstOf("cust-1", "cust-2", "cust-3", "cust-4", "cust-5")

	// Property 1: Single item order decreases stock by ordered quantity
	properties.Property("single item order decreases stock correctly",
		prop.ForAll(
			func(customerID string, quantity int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Use prod-2 (Wireless Mouse) which has high stock (199 after sample orders)
				product, _ := st.GetProduct("prod-2")
				initialStock := product.Stock

				// Ensure quantity doesn't exceed stock
				if quantity > initialStock {
					quantity = initialStock
				}

				// Create order
				order, err := service.CreateOrder(customerID, []models.OrderItem{
					{ProductID: "prod-2", Quantity: quantity},
				})

				// Should succeed
				if err != nil {
					return false
				}

				// Should return an order
				if order == nil {
					return false
				}

				// Stock should decrease by exactly the ordered quantity
				productAfter, _ := st.GetProduct("prod-2")
				expectedStock := initialStock - quantity
				if productAfter.Stock != expectedStock {
					return false
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1, 50), // Order between 1 and 50 items
		))

	// Property 2: Multiple items order decreases stock for each product
	properties.Property("multiple items order decreases stock for all products",
		prop.ForAll(
			func(customerID string, qty1 int, qty2 int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Use prod-2 (Wireless Mouse) and prod-5 (USB-C Cable) with high stock
				product2, _ := st.GetProduct("prod-2")
				initialStock2 := product2.Stock

				product5, _ := st.GetProduct("prod-5")
				initialStock5 := product5.Stock

				// Ensure quantities don't exceed stock
				if qty1 > initialStock2 {
					qty1 = initialStock2
				}
				if qty2 > initialStock5 {
					qty2 = initialStock5
				}

				// Create order with multiple items
				order, err := service.CreateOrder(customerID, []models.OrderItem{
					{ProductID: "prod-2", Quantity: qty1},
					{ProductID: "prod-5", Quantity: qty2},
				})

				// Should succeed
				if err != nil {
					return false
				}

				// Should return an order
				if order == nil {
					return false
				}

				// Stock should decrease by exactly the ordered quantities for both products
				product2After, _ := st.GetProduct("prod-2")
				product5After, _ := st.GetProduct("prod-5")

				expectedStock2 := initialStock2 - qty1
				expectedStock5 := initialStock5 - qty2

				if product2After.Stock != expectedStock2 || product5After.Stock != expectedStock5 {
					return false
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1, 30),
			gen.IntRange(1, 50),
		))

	// Property 3: Multiple orders for same product decrease stock cumulatively
	properties.Property("multiple orders decrease stock cumulatively",
		prop.ForAll(
			func(customerID string, numOrders int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Use prod-5 (USB-C Cable) which has very high stock (500 - 2 from sample = 498)
				product, _ := st.GetProduct("prod-5")
				initialStock := product.Stock

				totalOrdered := 0

				// Create multiple orders
				for i := 0; i < numOrders; i++ {
					quantity := 1 // Order 1 item each time

					order, err := service.CreateOrder(customerID, []models.OrderItem{
						{ProductID: "prod-5", Quantity: quantity},
					})

					// Should succeed
					if err != nil {
						return false
					}

					// Should return an order
					if order == nil {
						return false
					}

					totalOrdered += quantity
				}

				// Stock should decrease by total ordered quantity
				productAfter, _ := st.GetProduct("prod-5")
				expectedStock := initialStock - totalOrdered

				if productAfter.Stock != expectedStock {
					return false
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1, 20), // Create between 1 and 20 orders
		))

	// Property 4: Order with same product multiple times in items list
	properties.Property("order with duplicate products decreases stock correctly",
		prop.ForAll(
			func(customerID string, qty1 int, qty2 int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Use prod-5 (USB-C Cable) with high stock
				product, _ := st.GetProduct("prod-5")
				initialStock := product.Stock

				// Ensure total quantity doesn't exceed stock
				totalQty := qty1 + qty2
				if totalQty > initialStock {
					// Scale down proportionally
					scale := float64(initialStock) / float64(totalQty)
					qty1 = int(float64(qty1) * scale)
					qty2 = int(float64(qty2) * scale)
					if qty1 < 1 {
						qty1 = 1
					}
					if qty2 < 1 {
						qty2 = 1
					}
					totalQty = qty1 + qty2
				}

				// Create order with same product appearing twice
				order, err := service.CreateOrder(customerID, []models.OrderItem{
					{ProductID: "prod-5", Quantity: qty1},
					{ProductID: "prod-5", Quantity: qty2},
				})

				// Should succeed
				if err != nil {
					return false
				}

				// Should return an order
				if order == nil {
					return false
				}

				// Stock should decrease by sum of both quantities
				productAfter, _ := st.GetProduct("prod-5")
				expectedStock := initialStock - totalQty

				if productAfter.Stock != expectedStock {
					return false
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1, 50),
			gen.IntRange(1, 50),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_InvalidOrderIDReturnsError tests Property 11: Invalid Order ID Returns Error
// **Validates: Requirements 3.7**
//
// For any order ID that does not exist in the store, attempting to retrieve it
// should return an error response.
func TestProperty_InvalidOrderIDReturnsError(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Generator for invalid order IDs (IDs that don't exist in the store)
	genInvalidOrderID := gen.OneConstOf(
		"invalid-order",
		"nonexistent-order",
		"fake-order-123",
		"unknown-order",
		"order-999",
		"not-an-order",
	)

	// Property 1: Invalid order ID returns error
	properties.Property("invalid order ID returns error",
		prop.ForAll(
			func(invalidOrderID string) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Attempt to retrieve order with invalid ID
				order, err := service.GetOrder(invalidOrderID)

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				return true
			},
			genInvalidOrderID,
		))

	// Property 2: Empty order ID returns error
	properties.Property("empty order ID returns error",
		prop.ForAll(
			func() bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Attempt to retrieve order with empty ID
				order, err := service.GetOrder("")

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				return true
			},
		))

	// Property 3: Whitespace-only order ID returns error
	properties.Property("whitespace-only order ID returns error",
		prop.ForAll(
			func(numSpaces int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Create whitespace-only ID
				whitespaceID := strings.Repeat(" ", numSpaces)

				// Attempt to retrieve order with whitespace ID
				order, err := service.GetOrder(whitespaceID)

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				return true
			},
			gen.IntRange(1, 10), // 1 to 10 spaces
		))

	// Property 4: Random string order IDs return error
	properties.Property("random string order IDs return error",
		prop.ForAll(
			func(randomID string) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Get list of valid order IDs
				validOrders := service.ListOrders()
				validIDs := make(map[string]bool)
				for _, order := range validOrders {
					validIDs[order.ID] = true
				}

				// Skip if randomly generated ID happens to be valid
				if validIDs[randomID] {
					return true
				}

				// Attempt to retrieve order with random ID
				order, err := service.GetOrder(randomID)

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return an order
				if order != nil {
					return false
				}

				return true
			},
			gen.Identifier(), // Generate random identifiers
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_CustomerPurchaseHistoryCompleteness tests Property 14: Customer Purchase History Completeness
// **Validates: Requirements 4.4**
//
// For any valid customer ID, requesting purchase history should return exactly the set of orders
// where the customer ID matches, and no orders from other customers.
func TestProperty_CustomerPurchaseHistoryCompleteness(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Generator for valid customer IDs (from sample data)
	genValidCustomerID := gen.OneConstOf("cust-1", "cust-2", "cust-3", "cust-4", "cust-5")

	// Property 1: Customer purchase history contains only orders for that customer
	properties.Property("purchase history contains only customer's orders",
		prop.ForAll(
			func(customerID string) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Get customer's orders
				customerOrders, err := service.GetCustomerOrders(customerID)

				// Should not return an error
				if err != nil {
					return false
				}

				// All returned orders should belong to the customer
				for _, order := range customerOrders {
					if order.CustomerID != customerID {
						return false
					}
				}

				return true
			},
			genValidCustomerID,
		))

	// Property 2: Customer purchase history contains all orders for that customer
	properties.Property("purchase history contains all customer's orders",
		prop.ForAll(
			func(customerID string) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Get all orders
				allOrders := service.ListOrders()

				// Count orders that belong to this customer
				expectedCount := 0
				for _, order := range allOrders {
					if order.CustomerID == customerID {
						expectedCount++
					}
				}

				// Get customer's orders
				customerOrders, err := service.GetCustomerOrders(customerID)

				// Should not return an error
				if err != nil {
					return false
				}

				// Should return exactly the expected count
				if len(customerOrders) != expectedCount {
					return false
				}

				return true
			},
			genValidCustomerID,
		))

	// Property 3: After creating new orders, purchase history is updated
	properties.Property("purchase history updates after new orders",
		prop.ForAll(
			func(customerID string, numNewOrders int) bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Get initial order count for customer
				initialOrders, _ := service.GetCustomerOrders(customerID)
				initialCount := len(initialOrders)

				// Create new orders for this customer
				for i := 0; i < numNewOrders; i++ {
					_, err := service.CreateOrder(customerID, []models.OrderItem{
						{ProductID: "prod-5", Quantity: 1}, // Use high-stock product
					})

					// Should succeed
					if err != nil {
						return false
					}
				}

				// Get updated order count for customer
				updatedOrders, _ := service.GetCustomerOrders(customerID)
				updatedCount := len(updatedOrders)

				// Should have exactly initialCount + numNewOrders
				if updatedCount != initialCount+numNewOrders {
					return false
				}

				// All orders should still belong to this customer
				for _, order := range updatedOrders {
					if order.CustomerID != customerID {
						return false
					}
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1, 10), // Create between 1 and 10 new orders
		))

	// Property 4: Different customers have disjoint order sets
	properties.Property("different customers have disjoint order sets",
		prop.ForAll(
			func(customerID1 string, customerID2 string) bool {
				// Skip if same customer
				if customerID1 == customerID2 {
					return true
				}

				st := store.NewStore()
				service := NewOrderService(st)

				// Get orders for both customers
				orders1, _ := service.GetCustomerOrders(customerID1)
				orders2, _ := service.GetCustomerOrders(customerID2)

				// Create sets of order IDs
				orderIDs1 := make(map[string]bool)
				for _, order := range orders1 {
					orderIDs1[order.ID] = true
				}

				// Check that no order from customer2 appears in customer1's set
				for _, order := range orders2 {
					if orderIDs1[order.ID] {
						return false // Found overlap, which shouldn't happen
					}
				}

				return true
			},
			genValidCustomerID,
			genValidCustomerID,
		))

	// Property 5: Empty customer ID returns error
	properties.Property("empty customer ID returns error",
		prop.ForAll(
			func() bool {
				st := store.NewStore()
				service := NewOrderService(st)

				// Attempt to get orders with empty customer ID
				orders, err := service.GetCustomerOrders("")

				// Should return an error
				if err == nil {
					return false
				}

				// Should not return orders
				if orders != nil {
					return false
				}

				return true
			},
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
