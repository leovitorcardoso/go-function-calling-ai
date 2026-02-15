package services

import (
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/stretchr/testify/assert"
)

// TestCreateFunctionHandlers tests that all function handlers are created
func TestCreateFunctionHandlers(t *testing.T) {
	// Initialize store and services
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	// Create function handlers
	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Verify all expected handlers are present
	expectedHandlers := []string{
		"list_products",
		"search_products",
		"get_product",
		"list_customers",
		"search_customers",
		"get_customer",
		"create_order",
		"get_order",
		"list_orders",
		"get_customer_orders",
		"get_sales_stats",
		"get_top_products",
		"get_total_revenue",
	}

	assert.Len(t, handlers, len(expectedHandlers))

	for _, name := range expectedHandlers {
		assert.Contains(t, handlers, name, "Missing handler: %s", name)
		assert.NotNil(t, handlers[name], "Handler %s is nil", name)
	}
}

// TestFunctionHandler_ListProducts tests list_products handler
func TestFunctionHandler_ListProducts(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Execute handler
	result, err := handlers["list_products"](map[string]interface{}{})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is a slice of products
	products, ok := result.([]*models.Product)
	assert.True(t, ok)
	assert.NotEmpty(t, products)
}

// TestFunctionHandler_SearchProducts tests search_products handler
func TestFunctionHandler_SearchProducts(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Execute handler with query
	result, err := handlers["search_products"](map[string]interface{}{
		"query": "laptop",
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is a slice of products
	products, ok := result.([]*models.Product)
	assert.True(t, ok)
	assert.NotEmpty(t, products)
}

// TestFunctionHandler_SearchProducts_MissingQuery tests error when query is missing
func TestFunctionHandler_SearchProducts_MissingQuery(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Execute handler without query
	result, err := handlers["search_products"](map[string]interface{}{})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "query parameter is required")
}

// TestFunctionHandler_GetProduct tests get_product handler
func TestFunctionHandler_GetProduct(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Get a valid product ID from the store
	products := dataStore.ListProducts()
	assert.NotEmpty(t, products)
	validProductID := products[0].ID

	// Execute handler
	result, err := handlers["get_product"](map[string]interface{}{
		"product_id": validProductID,
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is a product
	product, ok := result.(*models.Product)
	assert.True(t, ok)
	assert.Equal(t, validProductID, product.ID)
}

// TestFunctionHandler_CreateOrder tests create_order handler
func TestFunctionHandler_CreateOrder(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Get valid customer and product IDs
	customers := dataStore.ListCustomers()
	products := dataStore.ListProducts()
	assert.NotEmpty(t, customers)
	assert.NotEmpty(t, products)

	customerID := customers[0].ID
	productID := products[0].ID

	// Execute handler
	result, err := handlers["create_order"](map[string]interface{}{
		"customer_id": customerID,
		"items": []interface{}{
			map[string]interface{}{
				"product_id": productID,
				"quantity":   float64(2), // JSON numbers are float64
			},
		},
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is an order
	order, ok := result.(*models.Order)
	assert.True(t, ok)
	assert.Equal(t, customerID, order.CustomerID)
	assert.Len(t, order.Items, 1)
	assert.Equal(t, productID, order.Items[0].ProductID)
	assert.Equal(t, 2, order.Items[0].Quantity)
}

// TestFunctionHandler_CreateOrder_InvalidItems tests error with invalid items
func TestFunctionHandler_CreateOrder_InvalidItems(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	customers := dataStore.ListCustomers()
	assert.NotEmpty(t, customers)
	customerID := customers[0].ID

	// Execute handler with invalid items (not an array)
	result, err := handlers["create_order"](map[string]interface{}{
		"customer_id": customerID,
		"items":       "not an array",
	})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "items must be an array")
}

// TestFunctionHandler_GetSalesStats tests get_sales_stats handler
func TestFunctionHandler_GetSalesStats(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Execute handler
	result, err := handlers["get_sales_stats"](map[string]interface{}{})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is sales stats
	stats, ok := result.(*models.SalesStats)
	assert.True(t, ok)
	assert.GreaterOrEqual(t, stats.TotalOrders, 0)
	assert.GreaterOrEqual(t, stats.TotalRevenue, 0.0)
}

// TestFunctionHandler_GetTopProducts tests get_top_products handler
func TestFunctionHandler_GetTopProducts(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Execute handler with default limit
	result, err := handlers["get_top_products"](map[string]interface{}{})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is a slice of top products
	products, ok := result.([]*models.TopProduct)
	assert.True(t, ok)
	assert.NotNil(t, products)
}

// TestFunctionHandler_GetTopProducts_WithLimit tests get_top_products with custom limit
func TestFunctionHandler_GetTopProducts_WithLimit(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Execute handler with custom limit
	result, err := handlers["get_top_products"](map[string]interface{}{
		"limit": float64(5),
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is a slice of top products
	products, ok := result.([]*models.TopProduct)
	assert.True(t, ok)
	assert.NotNil(t, products)
	assert.LessOrEqual(t, len(products), 5)
}

// TestFunctionHandler_GetTotalRevenue tests get_total_revenue handler
func TestFunctionHandler_GetTotalRevenue(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Execute handler
	result, err := handlers["get_total_revenue"](map[string]interface{}{})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result contains total_revenue
	resultMap, ok := result.(map[string]interface{})
	assert.True(t, ok)
	assert.Contains(t, resultMap, "total_revenue")

	revenue, ok := resultMap["total_revenue"].(float64)
	assert.True(t, ok)
	assert.GreaterOrEqual(t, revenue, 0.0)
}

// TestFunctionHandler_ListCustomers tests list_customers handler
func TestFunctionHandler_ListCustomers(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Execute handler
	result, err := handlers["list_customers"](map[string]interface{}{})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is a slice of customers
	customers, ok := result.([]*models.Customer)
	assert.True(t, ok)
	assert.NotEmpty(t, customers)
}

// TestFunctionHandler_GetCustomerOrders tests get_customer_orders handler
func TestFunctionHandler_GetCustomerOrders(t *testing.T) {
	dataStore := store.NewStore()
	productService := NewProductService(dataStore)
	customerService := NewCustomerService(dataStore)
	orderService := NewOrderService(dataStore)
	analyticsService := NewAnalyticsService(dataStore)

	handlers := CreateFunctionHandlers(productService, customerService, orderService, analyticsService)

	// Get a valid customer ID
	customers := dataStore.ListCustomers()
	assert.NotEmpty(t, customers)
	customerID := customers[0].ID

	// Execute handler
	result, err := handlers["get_customer_orders"](map[string]interface{}{
		"customer_id": customerID,
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Verify result is a slice of orders
	orders, ok := result.([]*models.Order)
	assert.True(t, ok)
	assert.NotNil(t, orders)
}
