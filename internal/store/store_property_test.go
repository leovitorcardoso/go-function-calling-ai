package store

import (
	"testing"
	"time"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// TestProperty_ProductRetrievalRoundTrip tests Property 2: Product Retrieval Round Trip
// **Validates: Requirements 1.3**
//
// For any valid product in the store, retrieving it by ID should return a product
// with identical field values.
func TestProperty_ProductRetrievalRoundTrip(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("retrieving a product by ID returns identical field values",
		prop.ForAll(
			func(product *models.Product) bool {
				// Create a store and add the product
				store := &Store{
					products:  make(map[string]*models.Product),
					customers: make(map[string]*models.Customer),
					orders:    make(map[string]*models.Order),
				}
				store.products[product.ID] = product

				// Retrieve the product by ID
				retrieved, err := store.GetProduct(product.ID)

				// Should not return an error
				if err != nil {
					return false
				}

				// Should return a product with identical field values
				return retrieved.ID == product.ID &&
					retrieved.Name == product.Name &&
					retrieved.Description == product.Description &&
					retrieved.Price == product.Price &&
					retrieved.Stock == product.Stock &&
					retrieved.Category == product.Category
			},
			genProduct(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// genProduct generates random valid Product instances for property testing
func genProduct() gopter.Gen {
	return gopter.CombineGens(
		gen.Identifier(),                    // ID
		gen.AlphaString().SuchThat(notEmpty), // Name
		gen.AnyString(),                     // Description
		gen.Float64Range(0.01, 10000.0),     // Price (positive)
		gen.IntRange(0, 10000),              // Stock (non-negative)
		gen.OneConstOf("Electronics", "Furniture", "Clothing", "Books", "Food"), // Category
	).Map(func(values []interface{}) *models.Product {
		return &models.Product{
			ID:          values[0].(string),
			Name:        values[1].(string),
			Description: values[2].(string),
			Price:       values[3].(float64),
			Stock:       values[4].(int),
			Category:    values[5].(string),
		}
	})
}

// TestProperty_CustomerRetrievalRoundTrip tests Property 5: Customer Retrieval Round Trip
// **Validates: Requirements 2.3**
//
// For any valid customer in the store, retrieving it by ID should return a customer
// with identical field values.
func TestProperty_CustomerRetrievalRoundTrip(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("retrieving a customer by ID returns identical field values",
		prop.ForAll(
			func(customer *models.Customer) bool {
				// Create a store and add the customer
				store := &Store{
					products:  make(map[string]*models.Product),
					customers: make(map[string]*models.Customer),
					orders:    make(map[string]*models.Order),
				}
				store.customers[customer.ID] = customer

				// Retrieve the customer by ID
				retrieved, err := store.GetCustomer(customer.ID)

				// Should not return an error
				if err != nil {
					return false
				}

				// Should return a customer with identical field values
				return retrieved.ID == customer.ID &&
					retrieved.Name == customer.Name &&
					retrieved.Email == customer.Email &&
					retrieved.Phone == customer.Phone &&
					retrieved.Address == customer.Address
			},
			genCustomer(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// genCustomer generates random valid Customer instances for property testing
func genCustomer() gopter.Gen {
	return gopter.CombineGens(
		gen.Identifier(),                    // ID
		gen.AlphaString().SuchThat(notEmpty), // Name
		genEmail(),                          // Email
		gen.RegexMatch(`\+?[0-9]{1,3}-[0-9]{3}-[0-9]{4}`), // Phone (optional format)
		gen.AnyString(),                     // Address
	).Map(func(values []interface{}) *models.Customer {
		return &models.Customer{
			ID:      values[0].(string),
			Name:    values[1].(string),
			Email:   values[2].(string),
			Phone:   values[3].(string),
			Address: values[4].(string),
		}
	})
}

// genEmail generates random valid email addresses
func genEmail() gopter.Gen {
	return gopter.CombineGens(
		gen.AlphaString().SuchThat(notEmpty),
		gen.OneConstOf("example.com", "test.com", "mail.com", "email.com"),
	).Map(func(values []interface{}) string {
		return values[0].(string) + "@" + values[1].(string)
	})
}

// notEmpty is a filter function that ensures strings are not empty
func notEmpty(s string) bool {
	return len(s) > 0
}

// TestProperty_OrderRetrievalRoundTrip tests Property 10: Order Retrieval Round Trip
// **Validates: Requirements 3.6**
//
// For any valid order in the store, retrieving it by ID should return an order
// with identical field values including complete customer and product details.
func TestProperty_OrderRetrievalRoundTrip(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("retrieving an order by ID returns identical field values",
		prop.ForAll(
			func(order *models.Order) bool {
				// Create a store and add the order
				store := &Store{
					products:  make(map[string]*models.Product),
					customers: make(map[string]*models.Customer),
					orders:    make(map[string]*models.Order),
				}
				store.orders[order.ID] = order

				// Retrieve the order by ID
				retrieved, err := store.GetOrder(order.ID)

				// Should not return an error
				if err != nil {
					return false
				}

				// Should return an order with identical field values
				if retrieved.ID != order.ID ||
					retrieved.CustomerID != order.CustomerID ||
					retrieved.Total != order.Total ||
					retrieved.Status != order.Status ||
					!retrieved.CreatedAt.Equal(order.CreatedAt) {
					return false
				}

				// Check that items are identical
				if len(retrieved.Items) != len(order.Items) {
					return false
				}

				for i := range order.Items {
					if retrieved.Items[i].ProductID != order.Items[i].ProductID ||
						retrieved.Items[i].Quantity != order.Items[i].Quantity ||
						retrieved.Items[i].Price != order.Items[i].Price {
						return false
					}
				}

				return true
			},
			genOrder(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// genOrder generates random valid Order instances for property testing
func genOrder() gopter.Gen {
	return gopter.CombineGens(
		gen.Identifier(),                    // ID
		gen.Identifier(),                    // CustomerID
		genOrderItems(),                     // Items
		gen.Float64Range(0.01, 100000.0),    // Total (positive)
		gen.OneConstOf("pending", "completed", "cancelled", "shipped"), // Status
		genTime(),                           // CreatedAt
	).Map(func(values []interface{}) *models.Order {
		return &models.Order{
			ID:         values[0].(string),
			CustomerID: values[1].(string),
			Items:      values[2].([]models.OrderItem),
			Total:      values[3].(float64),
			Status:     values[4].(string),
			CreatedAt:  values[5].(time.Time),
		}
	})
}

// genOrderItems generates a slice of random OrderItem instances
func genOrderItems() gopter.Gen {
	itemGen := gopter.CombineGens(
		gen.Identifier(),                 // ProductID
		gen.IntRange(1, 100),             // Quantity (positive)
		gen.Float64Range(0.01, 10000.0),  // Price (positive)
	).Map(func(values []interface{}) models.OrderItem {
		return models.OrderItem{
			ProductID: values[0].(string),
			Quantity:  values[1].(int),
			Price:     values[2].(float64),
		}
	})
	
	// Generate a fixed-size slice and then take a random subset
	return gopter.CombineGens(
		itemGen,
		itemGen,
		itemGen,
		itemGen,
		itemGen,
		gen.IntRange(1, 5),
	).Map(func(values []interface{}) []models.OrderItem {
		items := []models.OrderItem{
			values[0].(models.OrderItem),
			values[1].(models.OrderItem),
			values[2].(models.OrderItem),
			values[3].(models.OrderItem),
			values[4].(models.OrderItem),
		}
		n := values[5].(int)
		return items[:n]
	})
}

// genTime generates random time instances
func genTime() gopter.Gen {
	return gen.Int64Range(0, time.Now().Unix()).Map(func(timestamp int64) time.Time {
		return time.Unix(timestamp, 0)
	})
}

// TestProperty_ConcurrentDataModificationIntegrity tests Property 26: Concurrent Data Modifications Maintain Integrity
// **Validates: Requirements 9.1**
//
// For any set of concurrent requests that modify the same data, the final state should be
// consistent and reflect all modifications without data corruption.
func TestProperty_ConcurrentDataModificationIntegrity(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("concurrent modifications maintain data integrity",
		prop.ForAll(
			func(numGoroutines int, operations []string) bool {
				// Create a store with initial data
				store := NewStore()
				
				// Get initial state
				initialProducts := len(store.ListProducts())
				initialCustomers := len(store.ListCustomers())
				initialOrders := len(store.ListOrders())
				
				// Launch concurrent goroutines performing various operations
				done := make(chan bool, numGoroutines)
				
				for i := 0; i < numGoroutines; i++ {
					go func(idx int) {
						defer func() { done <- true }()
						
						// Perform the operation based on the operation type
						opIdx := idx % len(operations)
						op := operations[opIdx]
						
						switch op {
						case "read_product":
							// Read operations should never fail or panic
							products := store.ListProducts()
							if len(products) < initialProducts {
								// Data corruption: products disappeared
								t.Errorf("Products count decreased unexpectedly")
							}
							
						case "read_customer":
							customers := store.ListCustomers()
							if len(customers) < initialCustomers {
								t.Errorf("Customers count decreased unexpectedly")
							}
							
						case "read_order":
							orders := store.ListOrders()
							if len(orders) < initialOrders {
								t.Errorf("Orders count decreased unexpectedly")
							}
							
						case "search_product":
							// Search should not panic or corrupt data
							_ = store.SearchProducts("Laptop")
							
						case "search_customer":
							_ = store.SearchCustomers("John")
							
						case "create_order":
							// Try to create an order (may fail due to stock, but shouldn't corrupt data)
							_, _ = store.CreateOrder("cust-1", []models.OrderItem{
								{ProductID: "prod-5", Quantity: 1},
							})
							
						case "get_stats":
							// Analytics operations should not panic
							_ = store.GetSalesStats()
							
						case "get_top_products":
							_ = store.GetTopProducts(5)
						}
					}(i)
				}
				
				// Wait for all goroutines to complete
				for i := 0; i < numGoroutines; i++ {
					<-done
				}
				
				// Verify final state integrity
				finalProducts := store.ListProducts()
				finalCustomers := store.ListCustomers()
				finalOrders := store.ListOrders()
				
				// Products and customers should not have disappeared
				if len(finalProducts) < initialProducts {
					return false
				}
				if len(finalCustomers) < initialCustomers {
					return false
				}
				
				// Orders should only have increased (or stayed the same if all creates failed)
				if len(finalOrders) < initialOrders {
					return false
				}
				
				// Verify data consistency: all orders should reference valid customers and products
				for _, order := range finalOrders {
					// Check customer exists
					_, err := store.GetCustomer(order.CustomerID)
					if err != nil {
						return false
					}
					
					// Check all products in order exist
					for _, item := range order.Items {
						_, err := store.GetProduct(item.ProductID)
						if err != nil {
							return false
						}
					}
				}
				
				// Verify stock consistency: stock should never be negative
				for _, product := range finalProducts {
					if product.Stock < 0 {
						return false
					}
				}
				
				return true
			},
			gen.IntRange(5, 20), // Number of concurrent goroutines
			gen.SliceOfN(10, gen.OneConstOf(
				"read_product",
				"read_customer",
				"read_order",
				"search_product",
				"search_customer",
				"create_order",
				"get_stats",
				"get_top_products",
			)), // Operations to perform
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_ConcurrentOrderCreationUpdatesStockCorrectly tests Property 27: Concurrent Order Creation Updates Stock Correctly
// **Validates: Requirements 9.2**
//
// For any set of concurrent order creation requests for the same product, the final stock quantity
// should equal the initial stock minus the sum of all ordered quantities (assuming sufficient initial stock).
func TestProperty_ConcurrentOrderCreationUpdatesStockCorrectly(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("concurrent order creation updates stock atomically",
		prop.ForAll(
			func(numOrders int, quantityPerOrder int) bool {
				// Create a store with a product that has sufficient stock
				store := &Store{
					products:  make(map[string]*models.Product),
					customers: make(map[string]*models.Customer),
					orders:    make(map[string]*models.Order),
				}
				
				// Calculate initial stock to ensure all orders can be fulfilled
				initialStock := numOrders * quantityPerOrder + 100 // Extra buffer
				
				// Add a test product with sufficient stock
				store.products["test-product"] = &models.Product{
					ID:          "test-product",
					Name:        "Test Product",
					Description: "Product for concurrent testing",
					Price:       10.0,
					Stock:       initialStock,
					Category:    "Test",
				}
				
				// Add a test customer
				store.customers["test-customer"] = &models.Customer{
					ID:      "test-customer",
					Name:    "Test Customer",
					Email:   "test@example.com",
					Phone:   "+1-555-0000",
					Address: "Test Address",
				}
				
				// Track successful orders
				successfulOrders := make(chan bool, numOrders)
				
				// Launch concurrent order creation goroutines
				for i := 0; i < numOrders; i++ {
					go func() {
						items := []models.OrderItem{
							{ProductID: "test-product", Quantity: quantityPerOrder},
						}
						_, err := store.CreateOrder("test-customer", items)
						successfulOrders <- (err == nil)
					}()
				}
				
				// Wait for all goroutines to complete and count successful orders
				successCount := 0
				for i := 0; i < numOrders; i++ {
					if <-successfulOrders {
						successCount++
					}
				}
				
				// Get final stock
				product, err := store.GetProduct("test-product")
				if err != nil {
					return false
				}
				
				// Calculate expected final stock
				expectedStock := initialStock - (successCount * quantityPerOrder)
				
				// Verify stock was updated correctly
				if product.Stock != expectedStock {
					t.Logf("Stock mismatch: expected %d, got %d (initial: %d, successful orders: %d, quantity per order: %d)",
						expectedStock, product.Stock, initialStock, successCount, quantityPerOrder)
					return false
				}
				
				// Verify all successful orders were stored
				orders := store.ListOrders()
				if len(orders) != successCount {
					t.Logf("Order count mismatch: expected %d orders, got %d", successCount, len(orders))
					return false
				}
				
				// Verify each order has correct quantity
				for _, order := range orders {
					if len(order.Items) != 1 {
						return false
					}
					if order.Items[0].ProductID != "test-product" {
						return false
					}
					if order.Items[0].Quantity != quantityPerOrder {
						return false
					}
				}
				
				return true
			},
			gen.IntRange(5, 20),  // Number of concurrent orders
			gen.IntRange(1, 10),  // Quantity per order
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
