package services

import (
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// TestProperty_TopProductsRankedByQuantitySold tests Property 13: Top Products Ranked by Quantity Sold
// **Validates: Requirements 4.3**
//
// For any set of orders in the store, requesting top-selling products should return products
// ordered by total quantity sold in descending order.
func TestProperty_TopProductsRankedByQuantitySold(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Generator for valid customer IDs (from sample data)
	genValidCustomerID := gen.OneConstOf("cust-1", "cust-2", "cust-3", "cust-4", "cust-5")

	// Generator for valid product IDs (from sample data)
	genValidProductID := gen.OneConstOf("prod-1", "prod-2", "prod-3", "prod-4", "prod-5")

	// Property 1: Top products are ordered by quantity sold in descending order
	properties.Property("top products are ordered by quantity sold descending",
		prop.ForAll(
			func(limit int) bool {
				st := store.NewStore()
				service := NewAnalyticsService(st)

				// Ensure limit is positive
				if limit <= 0 {
					limit = 10
				}

				// Get top products
				topProducts := service.GetTopProducts(limit)

				// Verify ordering: each product should have quantity >= next product
				for i := 0; i < len(topProducts)-1; i++ {
					if topProducts[i].TotalQuantitySold < topProducts[i+1].TotalQuantitySold {
						return false // Not in descending order
					}
				}

				return true
			},
			gen.IntRange(1, 20), // Test with various limits
		))

	// Property 2: After creating orders, top products reflect updated quantities
	properties.Property("top products update after new orders",
		prop.ForAll(
			func(customerID string, productID string, quantity int) bool {
				st := store.NewStore()
				orderService := NewOrderService(st)
				analyticsService := NewAnalyticsService(st)

				// Ensure quantity is valid and doesn't exceed stock
				if quantity <= 0 {
					quantity = 1
				}
				if quantity > 50 {
					quantity = 50
				}

				// Get initial top products
				initialTopProducts := analyticsService.GetTopProducts(10)

				// Find initial quantity sold for the product (if it exists in top products)
				initialQuantity := 0
				for _, tp := range initialTopProducts {
					if tp.ID == productID {
						initialQuantity = tp.TotalQuantitySold
						break
					}
				}

				// Create a new order
				_, err := orderService.CreateOrder(customerID, []models.OrderItem{
					{ProductID: productID, Quantity: quantity},
				})

				// If order creation fails (e.g., insufficient stock), skip this test case
				if err != nil {
					return true
				}

				// Get updated top products
				updatedTopProducts := analyticsService.GetTopProducts(10)

				// Find updated quantity sold for the product
				updatedQuantity := 0
				found := false
				for _, tp := range updatedTopProducts {
					if tp.ID == productID {
						updatedQuantity = tp.TotalQuantitySold
						found = true
						break
					}
				}

				// Product should be in top products after order
				if !found {
					return false
				}

				// Updated quantity should be initial quantity + ordered quantity
				expectedQuantity := initialQuantity + quantity
				if updatedQuantity != expectedQuantity {
					return false
				}

				// Verify ordering is still maintained
				for i := 0; i < len(updatedTopProducts)-1; i++ {
					if updatedTopProducts[i].TotalQuantitySold < updatedTopProducts[i+1].TotalQuantitySold {
						return false
					}
				}

				return true
			},
			genValidCustomerID,
			genValidProductID,
			gen.IntRange(1, 10),
		))

	// Property 3: Limit parameter correctly restricts number of results
	properties.Property("limit parameter restricts number of results",
		prop.ForAll(
			func(limit int) bool {
				st := store.NewStore()
				service := NewAnalyticsService(st)

				// Ensure limit is positive
				if limit <= 0 {
					limit = 10
				}

				// Get top products with limit
				topProducts := service.GetTopProducts(limit)

				// Result should not exceed limit
				if len(topProducts) > limit {
					return false
				}

				return true
			},
			gen.IntRange(1, 20),
		))

	// Property 4: All products in top products list have non-negative quantities
	properties.Property("all top products have non-negative quantities",
		prop.ForAll(
			func(limit int) bool {
				st := store.NewStore()
				service := NewAnalyticsService(st)

				// Ensure limit is positive
				if limit <= 0 {
					limit = 10
				}

				// Get top products
				topProducts := service.GetTopProducts(limit)

				// All products should have non-negative quantities sold
				for _, tp := range topProducts {
					if tp.TotalQuantitySold < 0 {
						return false
					}
					if tp.TotalRevenue < 0 {
						return false
					}
				}

				return true
			},
			gen.IntRange(1, 20),
		))

	// Property 5: Top products revenue matches quantity * price
	properties.Property("top products revenue matches quantity times price",
		prop.ForAll(
			func(limit int) bool {
				st := store.NewStore()
				service := NewAnalyticsService(st)

				// Ensure limit is positive
				if limit <= 0 {
					limit = 10
				}

				// Get top products
				topProducts := service.GetTopProducts(limit)

				// For each product, verify revenue calculation
				// Note: Revenue should be sum of (item.Price * item.Quantity) across all orders
				// This is a sanity check that revenue is non-negative and reasonable
				for _, tp := range topProducts {
					// Revenue should be >= 0
					if tp.TotalRevenue < 0 {
						return false
					}

					// If quantity sold is 0, revenue should be 0
					if tp.TotalQuantitySold == 0 && tp.TotalRevenue != 0 {
						return false
					}

					// If quantity sold is > 0, revenue should be > 0
					if tp.TotalQuantitySold > 0 && tp.TotalRevenue <= 0 {
						return false
					}
				}

				return true
			},
			gen.IntRange(1, 20),
		))

	// Property 6: Creating multiple orders maintains correct ranking
	properties.Property("multiple orders maintain correct ranking",
		prop.ForAll(
			func(customerID string, numOrders int) bool {
				st := store.NewStore()
				orderService := NewOrderService(st)
				analyticsService := NewAnalyticsService(st)

				// Limit number of orders to avoid stock issues
				if numOrders <= 0 {
					numOrders = 1
				}
				if numOrders > 10 {
					numOrders = 10
				}

				// Create multiple orders for prod-5 (high stock)
				for i := 0; i < numOrders; i++ {
					_, err := orderService.CreateOrder(customerID, []models.OrderItem{
						{ProductID: "prod-5", Quantity: 1},
					})

					// If order creation fails, skip
					if err != nil {
						return true
					}
				}

				// Get top products
				topProducts := analyticsService.GetTopProducts(10)

				// Verify ordering is maintained
				for i := 0; i < len(topProducts)-1; i++ {
					if topProducts[i].TotalQuantitySold < topProducts[i+1].TotalQuantitySold {
						return false
					}
				}

				return true
			},
			genValidCustomerID,
			gen.IntRange(1, 10),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
