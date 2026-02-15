package store

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/google/uuid"
)

var (
	ErrProductNotFound  = errors.New("product not found")
	ErrCustomerNotFound = errors.New("customer not found")
	ErrOrderNotFound    = errors.New("order not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

// Store provides thread-safe access to in-memory data
type Store struct {
	products  map[string]*models.Product
	customers map[string]*models.Customer
	orders    map[string]*models.Order
	mu        sync.RWMutex
}

// NewStore creates and initializes a new Store with sample data
func NewStore() *Store {
	s := &Store{
		products:  make(map[string]*models.Product),
		customers: make(map[string]*models.Customer),
		orders:    make(map[string]*models.Order),
	}
	s.initializeSampleData()
	return s
}

// Product operations

// GetProduct retrieves a product by ID
func (s *Store) GetProduct(id string) (*models.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	product, exists := s.products[id]
	if !exists {
		return nil, ErrProductNotFound
	}
	// Return a copy to prevent external modifications
	productCopy := *product
	return &productCopy, nil
}

// ListProducts returns all products
func (s *Store) ListProducts() []*models.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()

	products := make([]*models.Product, 0, len(s.products))
	for _, product := range s.products {
		productCopy := *product
		products = append(products, &productCopy)
	}
	return products
}

// SearchProducts searches for products by name, description, or category
func (s *Store) SearchProducts(query string) []*models.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query = strings.ToLower(query)
	results := make([]*models.Product, 0)

	for _, product := range s.products {
		if strings.Contains(strings.ToLower(product.Name), query) ||
			strings.Contains(strings.ToLower(product.Description), query) ||
			strings.Contains(strings.ToLower(product.Category), query) {
			productCopy := *product
			results = append(results, &productCopy)
		}
	}
	return results
}

// Customer operations

// GetCustomer retrieves a customer by ID
func (s *Store) GetCustomer(id string) (*models.Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	customer, exists := s.customers[id]
	if !exists {
		return nil, ErrCustomerNotFound
	}
	// Return a copy to prevent external modifications
	customerCopy := *customer
	return &customerCopy, nil
}

// ListCustomers returns all customers
func (s *Store) ListCustomers() []*models.Customer {
	s.mu.RLock()
	defer s.mu.RUnlock()

	customers := make([]*models.Customer, 0, len(s.customers))
	for _, customer := range s.customers {
		customerCopy := *customer
		customers = append(customers, &customerCopy)
	}
	return customers
}

// SearchCustomers searches for customers by name, email, or phone
func (s *Store) SearchCustomers(query string) []*models.Customer {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query = strings.ToLower(query)
	results := make([]*models.Customer, 0)

	for _, customer := range s.customers {
		if strings.Contains(strings.ToLower(customer.Name), query) ||
			strings.Contains(strings.ToLower(customer.Email), query) ||
			strings.Contains(strings.ToLower(customer.Phone), query) {
			customerCopy := *customer
			results = append(results, &customerCopy)
		}
	}
	return results
}

// Order operations

// CreateOrder creates a new order with validation
func (s *Store) CreateOrder(customerID string, items []models.OrderItem) (*models.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Validate customer exists
	if _, exists := s.customers[customerID]; !exists {
		return nil, ErrCustomerNotFound
	}

	// Validate products exist and have sufficient stock
	for i, item := range items {
		product, exists := s.products[item.ProductID]
		if !exists {
			return nil, fmt.Errorf("product %s not found", item.ProductID)
		}
		if product.Stock < item.Quantity {
			return nil, fmt.Errorf("%w: product %s has only %d in stock", ErrInsufficientStock, item.ProductID, product.Stock)
		}
		// Set the price from the product
		items[i].Price = product.Price
	}

	// Calculate total
	var total float64
	for _, item := range items {
		total += item.Price * float64(item.Quantity)
	}

	// Create order
	order := &models.Order{
		ID:         uuid.New().String(),
		CustomerID: customerID,
		Items:      items,
		Total:      total,
		Status:     "pending",
		CreatedAt:  time.Now(),
	}

	// Update stock quantities
	for _, item := range items {
		s.products[item.ProductID].Stock -= item.Quantity
	}

	// Store order
	s.orders[order.ID] = order

	// Return a copy
	orderCopy := *order
	orderCopy.Items = make([]models.OrderItem, len(order.Items))
	copy(orderCopy.Items, order.Items)
	return &orderCopy, nil
}

// GetOrder retrieves an order by ID
func (s *Store) GetOrder(id string) (*models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	order, exists := s.orders[id]
	if !exists {
		return nil, ErrOrderNotFound
	}
	// Return a copy to prevent external modifications
	orderCopy := *order
	orderCopy.Items = make([]models.OrderItem, len(order.Items))
	copy(orderCopy.Items, order.Items)
	return &orderCopy, nil
}

// ListOrders returns all orders
func (s *Store) ListOrders() []*models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := make([]*models.Order, 0, len(s.orders))
	for _, order := range s.orders {
		orderCopy := *order
		orderCopy.Items = make([]models.OrderItem, len(order.Items))
		copy(orderCopy.Items, order.Items)
		orders = append(orders, &orderCopy)
	}
	return orders
}

// GetCustomerOrders returns all orders for a specific customer
func (s *Store) GetCustomerOrders(customerID string) []*models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := make([]*models.Order, 0)
	for _, order := range s.orders {
		if order.CustomerID == customerID {
			orderCopy := *order
			orderCopy.Items = make([]models.OrderItem, len(order.Items))
			copy(orderCopy.Items, order.Items)
			orders = append(orders, &orderCopy)
		}
	}
	return orders
}

// Analytics operations

// GetSalesStats calculates sales statistics
func (s *Store) GetSalesStats() *models.SalesStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	totalOrders := len(s.orders)
	var totalRevenue float64
	for _, order := range s.orders {
		totalRevenue += order.Total
	}

	var avgOrderValue float64
	if totalOrders > 0 {
		avgOrderValue = totalRevenue / float64(totalOrders)
	}

	return &models.SalesStats{
		TotalOrders:       totalOrders,
		TotalRevenue:      totalRevenue,
		AverageOrderValue: avgOrderValue,
	}
}

// GetTopProducts returns top-selling products ranked by quantity sold
func (s *Store) GetTopProducts(limit int) []*models.TopProduct {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Calculate sales metrics for each product
	productSales := make(map[string]*models.TopProduct)
	
	for _, order := range s.orders {
		for _, item := range order.Items {
			if _, exists := productSales[item.ProductID]; !exists {
				if product, ok := s.products[item.ProductID]; ok {
					productSales[item.ProductID] = &models.TopProduct{
						Product:           *product,
						TotalQuantitySold: 0,
						TotalRevenue:      0,
					}
				}
			}
			if tp, exists := productSales[item.ProductID]; exists {
				tp.TotalQuantitySold += item.Quantity
				tp.TotalRevenue += item.Price * float64(item.Quantity)
			}
		}
	}

	// Convert to slice and sort by quantity sold
	topProducts := make([]*models.TopProduct, 0, len(productSales))
	for _, tp := range productSales {
		topProducts = append(topProducts, tp)
	}

	// Simple bubble sort by TotalQuantitySold (descending)
	for i := 0; i < len(topProducts); i++ {
		for j := i + 1; j < len(topProducts); j++ {
			if topProducts[j].TotalQuantitySold > topProducts[i].TotalQuantitySold {
				topProducts[i], topProducts[j] = topProducts[j], topProducts[i]
			}
		}
	}

	// Apply limit
	if limit > 0 && limit < len(topProducts) {
		topProducts = topProducts[:limit]
	}

	return topProducts
}

// initializeSampleData populates the store with sample data
func (s *Store) initializeSampleData() {
	// Sample products (at least 5)
	s.products["prod-1"] = &models.Product{
		ID:          "prod-1",
		Name:        "Laptop",
		Description: "High-performance laptop for professionals",
		Price:       999.99,
		Stock:       50,
		Category:    "Electronics",
	}
	s.products["prod-2"] = &models.Product{
		ID:          "prod-2",
		Name:        "Wireless Mouse",
		Description: "Ergonomic wireless mouse with precision tracking",
		Price:       29.99,
		Stock:       200,
		Category:    "Electronics",
	}
	s.products["prod-3"] = &models.Product{
		ID:          "prod-3",
		Name:        "Office Chair",
		Description: "Comfortable ergonomic office chair",
		Price:       299.99,
		Stock:       30,
		Category:    "Furniture",
	}
	s.products["prod-4"] = &models.Product{
		ID:          "prod-4",
		Name:        "Desk Lamp",
		Description: "LED desk lamp with adjustable brightness",
		Price:       49.99,
		Stock:       100,
		Category:    "Furniture",
	}
	s.products["prod-5"] = &models.Product{
		ID:          "prod-5",
		Name:        "USB-C Cable",
		Description: "Durable USB-C charging cable",
		Price:       19.99,
		Stock:       500,
		Category:    "Electronics",
	}

	// Sample customers (at least 5)
	s.customers["cust-1"] = &models.Customer{
		ID:      "cust-1",
		Name:    "John Doe",
		Email:   "john@example.com",
		Phone:   "+1-555-0101",
		Address: "123 Main St, Springfield, IL",
	}
	s.customers["cust-2"] = &models.Customer{
		ID:      "cust-2",
		Name:    "Jane Smith",
		Email:   "jane@example.com",
		Phone:   "+1-555-0102",
		Address: "456 Oak Ave, Springfield, IL",
	}
	s.customers["cust-3"] = &models.Customer{
		ID:      "cust-3",
		Name:    "Bob Johnson",
		Email:   "bob@example.com",
		Phone:   "+1-555-0103",
		Address: "789 Pine Rd, Springfield, IL",
	}
	s.customers["cust-4"] = &models.Customer{
		ID:      "cust-4",
		Name:    "Alice Williams",
		Email:   "alice@example.com",
		Phone:   "+1-555-0104",
		Address: "321 Elm St, Springfield, IL",
	}
	s.customers["cust-5"] = &models.Customer{
		ID:      "cust-5",
		Name:    "Charlie Brown",
		Email:   "charlie@example.com",
		Phone:   "+1-555-0105",
		Address: "654 Maple Dr, Springfield, IL",
	}

	// Sample orders (at least 3)
	// Order 1: John Doe orders 1 Laptop + 1 Wireless Mouse
	s.orders["order-1"] = &models.Order{
		ID:         "order-1",
		CustomerID: "cust-1",
		Items: []models.OrderItem{
			{ProductID: "prod-1", Quantity: 1, Price: 999.99},
			{ProductID: "prod-2", Quantity: 1, Price: 29.99},
		},
		Total:     1029.98,
		Status:    "completed",
		CreatedAt: time.Now().Add(-48 * time.Hour),
	}
	s.products["prod-1"].Stock -= 1
	s.products["prod-2"].Stock -= 1

	// Order 2: Jane Smith orders 1 Office Chair + 1 Desk Lamp
	s.orders["order-2"] = &models.Order{
		ID:         "order-2",
		CustomerID: "cust-2",
		Items: []models.OrderItem{
			{ProductID: "prod-3", Quantity: 1, Price: 299.99},
			{ProductID: "prod-4", Quantity: 1, Price: 49.99},
		},
		Total:     349.98,
		Status:    "completed",
		CreatedAt: time.Now().Add(-24 * time.Hour),
	}
	s.products["prod-3"].Stock -= 1
	s.products["prod-4"].Stock -= 1

	// Order 3: Bob Johnson orders 2 USB-C Cables
	s.orders["order-3"] = &models.Order{
		ID:         "order-3",
		CustomerID: "cust-3",
		Items: []models.OrderItem{
			{ProductID: "prod-5", Quantity: 2, Price: 19.99},
		},
		Total:     39.98,
		Status:    "pending",
		CreatedAt: time.Now().Add(-1 * time.Hour),
	}
	s.products["prod-5"].Stock -= 2
}
