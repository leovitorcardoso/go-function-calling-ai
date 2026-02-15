# Design Document: Go Function Calling AI

## Overview

The Go Function Calling AI is a Golang-based RESTful service that integrates with Google's Gemini AI to provide an intelligent chatbot interface for managing sales data. The system uses Gemini's function-calling capabilities to allow natural language interactions with product, customer, order, and analytics endpoints.

The architecture follows a clean separation of concerns with:
- HTTP handlers for request/response processing
- Service layer for business logic
- In-memory data store with thread-safe access
- Gemini AI client for function-calling orchestration

All data is stored in-memory using Go structs and slices, with pre-populated sample data for immediate demonstration. The API is designed to be lightweight, using the Gin web framework for HTTP routing and the official Google GenAI Go SDK for Gemini integration.

## Architecture

### High-Level Architecture

```
┌─────────────┐
│   Client    │
│  (User/AI)  │
└──────┬──────┘
       │
       │ HTTP/JSON
       │
┌──────▼──────────────────────────────────────┐
│           Gin HTTP Server                    │
│  ┌────────────────────────────────────────┐ │
│  │         Router & Middleware            │ │
│  └────────────────────────────────────────┘ │
└──────┬──────────────────────────────────────┘
       │
       │
┌──────▼──────────────────────────────────────┐
│            Handler Layer                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  │
│  │ Product  │  │ Customer │  │  Order   │  │
│  │ Handler  │  │ Handler  │  │ Handler  │  │
│  └──────────┘  └──────────┘  └──────────┘  │
│  ┌──────────┐  ┌──────────────────────────┐ │
│  │Analytics │  │   Chatbot Handler        │ │
│  │ Handler  │  │  (Gemini Integration)    │ │
│  └──────────┘  └──────────────────────────┘ │
└──────┬──────────────────────────────────────┘
       │
       │
┌──────▼──────────────────────────────────────┐
│           Service Layer                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  │
│  │ Product  │  │ Customer │  │  Order   │  │
│  │ Service  │  │ Service  │  │ Service  │  │
│  └──────────┘  └──────────┘  └──────────┘  │
│  ┌──────────┐  ┌──────────────────────────┐ │
│  │Analytics │  │   Gemini AI Service      │ │
│  │ Service  │  │  (Function Orchestrator) │ │
│  └──────────┘  └──────────────────────────┘ │
└──────┬──────────────────────────────────────┘
       │
       │
┌──────▼──────────────────────────────────────┐
│         In-Memory Data Store                 │
│  ┌────────────────────────────────────────┐ │
│  │  Products, Customers, Orders           │ │
│  │  (Thread-safe with sync.RWMutex)       │ │
│  └────────────────────────────────────────┘ │
└──────────────────────────────────────────────┘
       │
       │ (External API Call)
       │
┌──────▼──────────────────────────────────────┐
│         Google Gemini AI API                 │
│  (Function Calling & Chat Completion)        │
└──────────────────────────────────────────────┘
```

### Component Responsibilities

1. **HTTP Server (Gin)**
   - Route registration and request routing
   - Middleware for logging, error handling, and CORS
   - Request validation and response formatting

2. **Handler Layer**
   - HTTP request/response handling
   - Input validation and sanitization
   - Error response formatting
   - Delegates business logic to services

3. **Service Layer**
   - Business logic implementation
   - Data validation and transformation
   - Coordinates between data store and external services
   - Gemini AI function-calling orchestration

4. **Data Store**
   - In-memory storage using Go structs and slices
   - Thread-safe access using sync.RWMutex
   - Sample data initialization

5. **Gemini AI Service**
   - Function declaration management
   - Chat session handling
   - Function call execution and response formatting
   - Conversation context management

## Components and Interfaces

### Data Models

```go
// Product represents an item available for sale
type Product struct {
    ID          string  `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    Stock       int     `json:"stock"`
    Category    string  `json:"category"`
}

// Customer represents a customer in the system
type Customer struct {
    ID      string `json:"id"`
    Name    string `json:"name"`
    Email   string `json:"email"`
    Phone   string `json:"phone"`
    Address string `json:"address"`
}

// OrderItem represents a single item in an order
type OrderItem struct {
    ProductID string  `json:"product_id"`
    Quantity  int     `json:"quantity"`
    Price     float64 `json:"price"`
}

// Order represents a customer order
type Order struct {
    ID         string      `json:"id"`
    CustomerID string      `json:"customer_id"`
    Items      []OrderItem `json:"items"`
    Total      float64     `json:"total"`
    Status     string      `json:"status"`
    CreatedAt  time.Time   `json:"created_at"`
}

// ChatRequest represents a chatbot message request
type ChatRequest struct {
    Message   string `json:"message" binding:"required"`
    SessionID string `json:"session_id,omitempty"`
}

// ChatResponse represents a chatbot message response
type ChatResponse struct {
    Message   string `json:"message"`
    SessionID string `json:"session_id"`
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
    Error   string   `json:"error"`
    Details []string `json:"details,omitempty"`
}

// SalesStats represents sales analytics data
type SalesStats struct {
    TotalOrders      int     `json:"total_orders"`
    TotalRevenue     float64 `json:"total_revenue"`
    AverageOrderValue float64 `json:"average_order_value"`
}

// TopProduct represents a product with sales metrics
type TopProduct struct {
    Product
    TotalQuantitySold int     `json:"total_quantity_sold"`
    TotalRevenue      float64 `json:"total_revenue"`
}
```

### Data Store Interface

```go
// Store provides thread-safe access to in-memory data
type Store struct {
    products  map[string]*Product
    customers map[string]*Customer
    orders    map[string]*Order
    mu        sync.RWMutex
}

// NewStore creates and initializes a new Store with sample data
func NewStore() *Store

// Product operations
func (s *Store) GetProduct(id string) (*Product, error)
func (s *Store) ListProducts() []*Product
func (s *Store) SearchProducts(query string) []*Product

// Customer operations
func (s *Store) GetCustomer(id string) (*Customer, error)
func (s *Store) ListCustomers() []*Customer
func (s *Store) SearchCustomers(query string) []*Customer

// Order operations
func (s *Store) CreateOrder(customerID string, items []OrderItem) (*Order, error)
func (s *Store) GetOrder(id string) (*Order, error)
func (s *Store) ListOrders() []*Order
func (s *Store) GetCustomerOrders(customerID string) []*Order

// Analytics operations
func (s *Store) GetSalesStats() *SalesStats
func (s *Store) GetTopProducts(limit int) []*TopProduct
```

### Service Interfaces

```go
// ProductService handles product-related business logic
type ProductService interface {
    GetProduct(id string) (*Product, error)
    ListProducts() []*Product
    SearchProducts(query string) []*Product
}

// CustomerService handles customer-related business logic
type CustomerService interface {
    GetCustomer(id string) (*Customer, error)
    ListCustomers() []*Customer
    SearchCustomers(query string) []*Customer
}

// OrderService handles order-related business logic
type OrderService interface {
    CreateOrder(customerID string, items []OrderItem) (*Order, error)
    GetOrder(id string) (*Order, error)
    ListOrders() []*Order
    GetCustomerOrders(customerID string) []*Order
}

// AnalyticsService handles sales analytics
type AnalyticsService interface {
    GetSalesStats() *SalesStats
    GetTopProducts(limit int) []*TopProduct
    GetTotalRevenue() float64
}

// GeminiService handles Gemini AI integration
type GeminiService interface {
    ProcessChatMessage(message string, sessionID string) (string, string, error)
    RegisterFunctionHandlers(handlers map[string]FunctionHandler)
}

// FunctionHandler is a function that executes a tool call
type FunctionHandler func(args map[string]interface{}) (interface{}, error)
```

### HTTP Endpoints

#### Product Endpoints
- `GET /api/products` - List all products
- `GET /api/products/:id` - Get product by ID
- `GET /api/products/search?q=query` - Search products

#### Customer Endpoints
- `GET /api/customers` - List all customers
- `GET /api/customers/:id` - Get customer by ID
- `GET /api/customers/search?q=query` - Search customers

#### Order Endpoints
- `POST /api/orders` - Create a new order
- `GET /api/orders` - List all orders
- `GET /api/orders/:id` - Get order by ID
- `GET /api/customers/:id/orders` - Get customer's orders

#### Analytics Endpoints
- `GET /api/analytics/stats` - Get sales statistics
- `GET /api/analytics/top-products` - Get top-selling products
- `GET /api/analytics/revenue` - Get total revenue

#### Chatbot Endpoint
- `POST /api/chat` - Send message to chatbot

### Gemini AI Function Declarations

The system defines function declarations for all API operations that can be invoked by Gemini AI:

```go
// Function declarations for Gemini AI
var functionDeclarations = []genai.FunctionDeclaration{
    {
        Name:        "list_products",
        Description: "Lists all available products in the inventory",
        Parameters: map[string]interface{}{
            "type":       "object",
            "properties": map[string]interface{}{},
        },
    },
    {
        Name:        "search_products",
        Description: "Searches for products by name, description, or category",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "query": map[string]interface{}{
                    "type":        "string",
                    "description": "Search query to match against product name, description, or category",
                },
            },
            "required": []string{"query"},
        },
    },
    {
        Name:        "get_product",
        Description: "Gets detailed information about a specific product by ID",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "product_id": map[string]interface{}{
                    "type":        "string",
                    "description": "The unique identifier of the product",
                },
            },
            "required": []string{"product_id"},
        },
    },
    {
        Name:        "list_customers",
        Description: "Lists all customers in the system",
        Parameters: map[string]interface{}{
            "type":       "object",
            "properties": map[string]interface{}{},
        },
    },
    {
        Name:        "search_customers",
        Description: "Searches for customers by name, email, or phone",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "query": map[string]interface{}{
                    "type":        "string",
                    "description": "Search query to match against customer name, email, or phone",
                },
            },
            "required": []string{"query"},
        },
    },
    {
        Name:        "get_customer",
        Description: "Gets detailed information about a specific customer by ID",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "customer_id": map[string]interface{}{
                    "type":        "string",
                    "description": "The unique identifier of the customer",
                },
            },
            "required": []string{"customer_id"},
        },
    },
    {
        Name:        "create_order",
        Description: "Creates a new order for a customer with specified products and quantities",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "customer_id": map[string]interface{}{
                    "type":        "string",
                    "description": "The unique identifier of the customer placing the order",
                },
                "items": map[string]interface{}{
                    "type": "array",
                    "items": map[string]interface{}{
                        "type": "object",
                        "properties": map[string]interface{}{
                            "product_id": map[string]interface{}{
                                "type":        "string",
                                "description": "The unique identifier of the product",
                            },
                            "quantity": map[string]interface{}{
                                "type":        "integer",
                                "description": "The quantity of the product to order",
                            },
                        },
                        "required": []string{"product_id", "quantity"},
                    },
                    "description": "List of products and quantities to order",
                },
            },
            "required": []string{"customer_id", "items"},
        },
    },
    {
        Name:        "get_order",
        Description: "Gets detailed information about a specific order by ID",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "order_id": map[string]interface{}{
                    "type":        "string",
                    "description": "The unique identifier of the order",
                },
            },
            "required": []string{"order_id"},
        },
    },
    {
        Name:        "list_orders",
        Description: "Lists all orders in the system",
        Parameters: map[string]interface{}{
            "type":       "object",
            "properties": map[string]interface{}{},
        },
    },
    {
        Name:        "get_customer_orders",
        Description: "Gets all orders for a specific customer",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "customer_id": map[string]interface{}{
                    "type":        "string",
                    "description": "The unique identifier of the customer",
                },
            },
            "required": []string{"customer_id"},
        },
    },
    {
        Name:        "get_sales_stats",
        Description: "Gets sales statistics including total orders, revenue, and average order value",
        Parameters: map[string]interface{}{
            "type":       "object",
            "properties": map[string]interface{}{},
        },
    },
    {
        Name:        "get_top_products",
        Description: "Gets the top-selling products ranked by quantity sold",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "limit": map[string]interface{}{
                    "type":        "integer",
                    "description": "Maximum number of products to return (default: 10)",
                },
            },
        },
    },
    {
        Name:        "get_total_revenue",
        Description: "Gets the total revenue from all orders",
        Parameters: map[string]interface{}{
            "type":       "object",
            "properties": map[string]interface{}{},
        },
    },
}
```

### Gemini AI Integration Flow

1. **User sends message** → POST /api/chat with natural language message
2. **Handler receives request** → Validates and passes to GeminiService
3. **GeminiService processes**:
   - Sends message to Gemini AI with function declarations
   - Gemini AI analyzes message and determines if function calls are needed
4. **If function calls are returned**:
   - Extract function name and arguments
   - Look up registered function handler
   - Execute function handler with arguments
   - Collect results
   - Send results back to Gemini AI as function responses
5. **Gemini AI generates final response** → Natural language response incorporating function results
6. **Return response to user** → JSON response with message and session ID

### Session Management

Sessions are managed using a simple in-memory map with session IDs:

```go
type Session struct {
    ID       string
    History  []genai.Content
    LastUsed time.Time
}

type SessionManager struct {
    sessions map[string]*Session
    mu       sync.RWMutex
}
```

Sessions store conversation history to maintain context across multiple requests. Sessions expire after 30 minutes of inactivity.

## Data Models

### Sample Data Initialization

The system pre-populates the following sample data on startup:

**Products** (5 items):
- Laptop (Electronics, $999.99, stock: 50)
- Wireless Mouse (Electronics, $29.99, stock: 200)
- Office Chair (Furniture, $299.99, stock: 30)
- Desk Lamp (Furniture, $49.99, stock: 100)
- USB-C Cable (Electronics, $19.99, stock: 500)

**Customers** (5 items):
- John Doe (john@example.com)
- Jane Smith (jane@example.com)
- Bob Johnson (bob@example.com)
- Alice Williams (alice@example.com)
- Charlie Brown (charlie@example.com)

**Orders** (3 items):
- Order 1: John Doe orders 1 Laptop + 1 Wireless Mouse
- Order 2: Jane Smith orders 1 Office Chair + 1 Desk Lamp
- Order 3: Bob Johnson orders 2 USB-C Cables

### Data Validation Rules

**Product Validation**:
- ID: Required, non-empty string
- Name: Required, non-empty string
- Price: Required, must be > 0
- Stock: Required, must be >= 0

**Customer Validation**:
- ID: Required, non-empty string
- Name: Required, non-empty string
- Email: Required, valid email format
- Phone: Optional, valid phone format if provided

**Order Validation**:
- CustomerID: Required, must exist in customers
- Items: Required, non-empty array
- Each item must have valid ProductID (exists in products)
- Each item quantity must be > 0
- Each item quantity must not exceed available stock

**Chat Request Validation**:
- Message: Required, non-empty string
- SessionID: Optional, valid UUID format if provided


## Correctness Properties

A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.

### Property 1: Product Search Returns Matching Results

*For any* product search query and any set of products in the store, all returned products should match the search criteria (name, description, or category contains the query string, case-insensitive).

**Validates: Requirements 1.2**

### Property 2: Product Retrieval Round Trip

*For any* valid product in the store, retrieving it by ID should return a product with identical field values.

**Validates: Requirements 1.3**

### Property 3: Invalid Product ID Returns Error

*For any* product ID that does not exist in the store, attempting to retrieve it should return an error response.

**Validates: Requirements 1.4**

### Property 4: Customer Search Returns Matching Results

*For any* customer search query and any set of customers in the store, all returned customers should match the search criteria (name, email, or phone contains the query string, case-insensitive).

**Validates: Requirements 2.2**

### Property 5: Customer Retrieval Round Trip

*For any* valid customer in the store, retrieving it by ID should return a customer with identical field values.

**Validates: Requirements 2.3**

### Property 6: Invalid Customer ID Returns Error

*For any* customer ID that does not exist in the store, attempting to retrieve it should return an error response.

**Validates: Requirements 2.4**

### Property 7: Valid Order Creation Generates Unique ID

*For any* valid order creation request (valid customer ID, valid product IDs, sufficient stock), the created order should have a unique order ID that differs from all existing order IDs.

**Validates: Requirements 3.2**

### Property 8: Invalid Customer or Product ID in Order Returns Error

*For any* order creation request with either an invalid customer ID or any invalid product ID, the API should return an error response and not create the order.

**Validates: Requirements 3.3**

### Property 9: Insufficient Stock Prevents Order Creation

*For any* order creation request where the requested quantity exceeds available stock for any product, the API should return an error response and not create the order.

**Validates: Requirements 3.4**

### Property 10: Order Retrieval Round Trip

*For any* valid order in the store, retrieving it by ID should return an order with identical field values including complete customer and product details.

**Validates: Requirements 3.6**

### Property 11: Invalid Order ID Returns Error

*For any* order ID that does not exist in the store, attempting to retrieve it should return an error response.

**Validates: Requirements 3.7**

### Property 12: Order Creation Updates Stock

*For any* successful order creation, the stock quantity for each ordered product should decrease by exactly the ordered quantity.

**Validates: Requirements 3.8**

### Property 13: Top Products Ranked by Quantity Sold

*For any* set of orders in the store, requesting top-selling products should return products ordered by total quantity sold in descending order.

**Validates: Requirements 4.3**

### Property 14: Customer Purchase History Completeness

*For any* valid customer ID, requesting purchase history should return exactly the set of orders where the customer ID matches, and no orders from other customers.

**Validates: Requirements 4.4**

### Property 15: Successful Requests Return Correct Status Codes

*For any* valid request that completes successfully, the API should return status code 200 for retrievals or 201 for creations.

**Validates: Requirements 5.3**

### Property 16: Client Errors Return 4xx Status Codes

*For any* request that fails due to client error (invalid input, missing fields, validation failure), the API should return a 4xx status code with a descriptive error message.

**Validates: Requirements 5.4**

### Property 17: JSON Round Trip

*For any* endpoint, sending a valid JSON request should result in a valid JSON response that can be parsed without errors.

**Validates: Requirements 5.6**

### Property 18: Invalid Data Returns Validation Errors

*For any* request with invalid data (wrong types, missing required fields, business rule violations), the API should return validation errors describing the issues.

**Validates: Requirements 5.7**

### Property 19: Function Calls Are Executed Correctly

*For any* function call response from Gemini AI with valid function name and arguments, the API should execute the corresponding function handler and return the result.

**Validates: Requirements 6.3**

### Property 20: Function Execution Errors Are Reported

*For any* function execution that fails, the API should report the error back to Gemini AI in a format that allows appropriate user communication.

**Validates: Requirements 6.6**

### Property 21: Session Context Preservation

*For any* sequence of chatbot requests with the same session ID, the conversation history should be maintained and accessible across all requests in the sequence.

**Validates: Requirements 6.7**

### Property 22: Malformed JSON Returns 400 Error

*For any* endpoint receiving malformed JSON in the request body, the API should return a 400 status code with details about the parsing error.

**Validates: Requirements 7.1**

### Property 23: Missing Required Fields Returns 400 Error

*For any* request missing required fields, the API should return a 400 status code with a list of the missing fields.

**Validates: Requirements 7.2**

### Property 24: Type Mismatches Return Validation Errors

*For any* request with fields that have incorrect data types, the API should return appropriate validation errors indicating the type mismatches.

**Validates: Requirements 7.4**

### Property 25: Business Rule Violations Return Descriptive Errors

*For any* request that violates business rules (negative quantities, invalid email formats, etc.), the API should return descriptive validation errors explaining the violations.

**Validates: Requirements 7.5**

### Property 26: Concurrent Data Modifications Maintain Integrity

*For any* set of concurrent requests that modify the same data, the final state should be consistent and reflect all modifications without data corruption.

**Validates: Requirements 9.1**

### Property 27: Concurrent Order Creation Updates Stock Correctly

*For any* set of concurrent order creation requests for the same product, the final stock quantity should equal the initial stock minus the sum of all ordered quantities (assuming sufficient initial stock).

**Validates: Requirements 9.2**

## Error Handling

### Error Response Format

All error responses follow a consistent JSON structure:

```json
{
  "error": "Brief error description",
  "details": ["Detailed error message 1", "Detailed error message 2"]
}
```

### Error Categories

1. **Validation Errors (400 Bad Request)**
   - Malformed JSON
   - Missing required fields
   - Invalid data types
   - Business rule violations (negative quantities, invalid formats)
   - Invalid IDs (non-existent resources)

2. **Not Found Errors (404 Not Found)**
   - Resource not found by ID
   - Endpoint not found

3. **Server Errors (500 Internal Server Error)**
   - Unexpected errors during processing
   - Gemini AI API failures
   - Data store corruption

### Error Handling Strategy

1. **Input Validation**: Validate all inputs at the handler layer before passing to services
2. **Graceful Degradation**: If Gemini AI is unavailable, return appropriate error message
3. **Error Logging**: Log all errors with context (request ID, timestamp, stack trace)
4. **Error Recovery**: Use panic recovery middleware to catch unexpected errors
5. **Timeout Handling**: Set reasonable timeouts for Gemini AI API calls (30 seconds)

### Gemini AI Error Handling

When Gemini AI integration fails:
- Log the error with full context
- Return user-friendly error message
- Do not expose internal API keys or sensitive information
- Provide fallback response when possible

## Testing Strategy

### Dual Testing Approach

The testing strategy combines unit tests and property-based tests to ensure comprehensive coverage:

- **Unit tests**: Verify specific examples, edge cases, and error conditions
- **Property tests**: Verify universal properties across all inputs

Both approaches are complementary and necessary for comprehensive coverage. Unit tests catch concrete bugs and validate specific scenarios, while property tests verify general correctness across a wide range of inputs.

### Property-Based Testing

Property-based tests will be implemented using the [gopter](https://github.com/leanovate/gopter) library for Go. Each property test will:

- Run a minimum of 100 iterations with randomized inputs
- Reference the corresponding design document property
- Use the tag format: **Feature: go-function-calling-ai, Property {number}: {property_text}**

Example property test structure:

```go
func TestProperty_ProductSearchReturnsMatchingResults(t *testing.T) {
    // Feature: go-function-calling-ai, Property 1: Product Search Returns Matching Results
    properties := gopter.NewProperties(nil)
    
    properties.Property("all returned products match search criteria", 
        prop.ForAll(
            func(products []Product, query string) bool {
                store := NewStoreWithProducts(products)
                results := store.SearchProducts(query)
                
                for _, product := range results {
                    if !matchesQuery(product, query) {
                        return false
                    }
                }
                return true
            },
            genProducts(),
            gen.AnyString(),
        ))
    
    properties.TestingRun(t, gopter.ConsoleReporter(false))
}
```

### Unit Testing

Unit tests will focus on:

1. **Specific Examples**: Test known scenarios with predictable outcomes
2. **Edge Cases**: Empty lists, boundary values, special characters
3. **Error Conditions**: Invalid inputs, missing data, constraint violations
4. **Integration Points**: Handler-service interactions, service-store interactions

Example unit test structure:

```go
func TestCreateOrder_ValidOrder(t *testing.T) {
    store := NewStore()
    service := NewOrderService(store)
    
    order, err := service.CreateOrder("customer-1", []OrderItem{
        {ProductID: "product-1", Quantity: 2},
    })
    
    assert.NoError(t, err)
    assert.NotEmpty(t, order.ID)
    assert.Equal(t, "customer-1", order.CustomerID)
}

func TestCreateOrder_InsufficientStock(t *testing.T) {
    store := NewStore()
    service := NewOrderService(store)
    
    _, err := service.CreateOrder("customer-1", []OrderItem{
        {ProductID: "product-1", Quantity: 1000}, // Exceeds stock
    })
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "insufficient stock")
}
```

### Test Coverage Goals

- Minimum 80% code coverage
- 100% coverage of error handling paths
- All correctness properties implemented as property tests
- All edge cases covered by unit tests

### Integration Testing

Integration tests will verify:
- End-to-end HTTP request/response flows
- Gemini AI integration (using mocked Gemini client)
- Concurrent request handling
- Session management

### Testing Tools

- **Testing Framework**: Go standard library `testing` package
- **Property-Based Testing**: `gopter` library
- **Assertions**: `testify/assert` library
- **HTTP Testing**: `httptest` package
- **Mocking**: `testify/mock` library for Gemini AI client

### Test Organization

```
go-function-calling-ai/
├── internal/
│   ├── handlers/
│   │   ├── product_handler.go
│   │   ├── product_handler_test.go
│   │   └── product_handler_property_test.go
│   ├── services/
│   │   ├── product_service.go
│   │   ├── product_service_test.go
│   │   └── product_service_property_test.go
│   └── store/
│       ├── store.go
│       ├── store_test.go
│       └── store_property_test.go
```

Each component has:
- `*_test.go`: Unit tests for specific examples and edge cases
- `*_property_test.go`: Property-based tests for universal properties
