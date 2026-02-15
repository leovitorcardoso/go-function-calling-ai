package services

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
)

// CreateFunctionHandlers creates all function handlers for Gemini AI
func CreateFunctionHandlers(
	productService *ProductService,
	customerService *CustomerService,
	orderService *OrderService,
	analyticsService *AnalyticsService,
) map[string]FunctionHandler {
	handlers := make(map[string]FunctionHandler)

	// Product handlers
	handlers["list_products"] = func(args map[string]interface{}) (interface{}, error) {
		products := productService.ListProducts()
		return products, nil
	}

	handlers["search_products"] = func(args map[string]interface{}) (interface{}, error) {
		query, ok := args["query"].(string)
		if !ok {
			return nil, errors.New("query parameter is required and must be a string")
		}
		products := productService.SearchProducts(query)
		return products, nil
	}

	handlers["get_product"] = func(args map[string]interface{}) (interface{}, error) {
		productID, ok := args["product_id"].(string)
		if !ok {
			return nil, errors.New("product_id parameter is required and must be a string")
		}
		product, err := productService.GetProduct(productID)
		if err != nil {
			return nil, err
		}
		return product, nil
	}

	// Customer handlers
	handlers["list_customers"] = func(args map[string]interface{}) (interface{}, error) {
		customers := customerService.ListCustomers()
		return customers, nil
	}

	handlers["search_customers"] = func(args map[string]interface{}) (interface{}, error) {
		query, ok := args["query"].(string)
		if !ok {
			return nil, errors.New("query parameter is required and must be a string")
		}
		customers := customerService.SearchCustomers(query)
		return customers, nil
	}

	handlers["get_customer"] = func(args map[string]interface{}) (interface{}, error) {
		customerID, ok := args["customer_id"].(string)
		if !ok {
			return nil, errors.New("customer_id parameter is required and must be a string")
		}
		customer, err := customerService.GetCustomer(customerID)
		if err != nil {
			return nil, err
		}
		return customer, nil
	}

	// Order handlers
	handlers["create_order"] = func(args map[string]interface{}) (interface{}, error) {
		customerID, ok := args["customer_id"].(string)
		if !ok {
			return nil, errors.New("customer_id parameter is required and must be a string")
		}

		itemsRaw, ok := args["items"]
		if !ok {
			return nil, errors.New("items parameter is required")
		}

		// Convert items to []models.OrderItem
		// The items come as []interface{} containing map[string]interface{}
		itemsSlice, ok := itemsRaw.([]interface{})
		if !ok {
			return nil, errors.New("items must be an array")
		}

		items := make([]models.OrderItem, 0, len(itemsSlice))
		for i, itemRaw := range itemsSlice {
			itemMap, ok := itemRaw.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("item at index %d is not a valid object", i)
			}

			productID, ok := itemMap["product_id"].(string)
			if !ok {
				return nil, fmt.Errorf("item at index %d: product_id is required and must be a string", i)
			}

			// Handle quantity as either float64 (from JSON) or int
			var quantity int
			switch v := itemMap["quantity"].(type) {
			case float64:
				quantity = int(v)
			case int:
				quantity = v
			default:
				return nil, fmt.Errorf("item at index %d: quantity is required and must be a number", i)
			}

			items = append(items, models.OrderItem{
				ProductID: productID,
				Quantity:  quantity,
			})
		}

		order, err := orderService.CreateOrder(customerID, items)
		if err != nil {
			return nil, err
		}
		return order, nil
	}

	handlers["get_order"] = func(args map[string]interface{}) (interface{}, error) {
		orderID, ok := args["order_id"].(string)
		if !ok {
			return nil, errors.New("order_id parameter is required and must be a string")
		}
		order, err := orderService.GetOrder(orderID)
		if err != nil {
			return nil, err
		}
		return order, nil
	}

	handlers["list_orders"] = func(args map[string]interface{}) (interface{}, error) {
		orders := orderService.ListOrders()
		return orders, nil
	}

	handlers["get_customer_orders"] = func(args map[string]interface{}) (interface{}, error) {
		customerID, ok := args["customer_id"].(string)
		if !ok {
			return nil, errors.New("customer_id parameter is required and must be a string")
		}
		orders, err := orderService.GetCustomerOrders(customerID)
		if err != nil {
			return nil, err
		}
		return orders, nil
	}

	// Analytics handlers
	handlers["get_sales_stats"] = func(args map[string]interface{}) (interface{}, error) {
		stats := analyticsService.GetSalesStats()
		return stats, nil
	}

	handlers["get_top_products"] = func(args map[string]interface{}) (interface{}, error) {
		limit := 10 // default
		if limitRaw, ok := args["limit"]; ok {
			switch v := limitRaw.(type) {
			case float64:
				limit = int(v)
			case int:
				limit = v
			}
		}
		products := analyticsService.GetTopProducts(limit)
		return products, nil
	}

	handlers["get_total_revenue"] = func(args map[string]interface{}) (interface{}, error) {
		revenue := analyticsService.GetTotalRevenue()
		return map[string]interface{}{
			"total_revenue": revenue,
		}, nil
	}

	return handlers
}

// Helper function to convert interface{} to specific types
func convertToOrderItems(itemsRaw interface{}) ([]models.OrderItem, error) {
	// Try to marshal and unmarshal through JSON for type conversion
	jsonData, err := json.Marshal(itemsRaw)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal items: %w", err)
	}

	var items []models.OrderItem
	if err := json.Unmarshal(jsonData, &items); err != nil {
		return nil, fmt.Errorf("failed to unmarshal items: %w", err)
	}

	return items, nil
}
