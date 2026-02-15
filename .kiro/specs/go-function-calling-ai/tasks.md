# Implementation Plan: Go Function Calling AI

## Overview

This implementation plan breaks down the Go Function Calling AI into discrete, incremental coding tasks. Each task builds on previous work, starting with core data structures and progressing through services, handlers, and finally the Gemini AI integration. The plan includes property-based tests and unit tests to ensure correctness at each step.

## Tasks

- [x] 1. Set up project structure and dependencies
  - Create Go module with `go mod init`
  - Add dependencies: Gin web framework, Google GenAI SDK, gopter for property testing, testify for assertions
  - Create directory structure: `cmd/`, `internal/handlers/`, `internal/services/`, `internal/store/`, `internal/models/`
  - Create main.go entry point
  - _Requirements: 8.1, 8.2, 8.3_

- [ ] 2. Implement data models and store
  - [x] 2.1 Define data models (Product, Customer, Order, OrderItem)
    - Create structs with JSON tags in `internal/models/`
    - Include validation tags for required fields
    - _Requirements: 1.1, 2.1, 3.1_

  - [x] 2.2 Implement in-memory store with thread-safe access
    - Create Store struct with maps and sync.RWMutex
    - Implement CRUD operations for products, customers, and orders
    - Add sample data initialization function
    - _Requirements: 1.5, 2.5, 3.9, 9.3_

  - [x] 2.3 Write property test for product retrieval round trip
    - **Property 2: Product Retrieval Round Trip**
    - **Validates: Requirements 1.3**

  - [x] 2.4 Write property test for customer retrieval round trip
    - **Property 5: Customer Retrieval Round Trip**
    - **Validates: Requirements 2.3**

  - [x] 2.5 Write property test for order retrieval round trip
    - **Property 10: Order Retrieval Round Trip**
    - **Validates: Requirements 3.6**

  - [x] 2.6 Write unit tests for store initialization
    - Test that store initializes with at least 5 products, 5 customers, and 3 orders
    - _Requirements: 1.5, 2.5, 3.9_

- [ ] 3. Implement product service and handlers
  - [x] 3.1 Create ProductService with business logic
    - Implement GetProduct, ListProducts, SearchProducts methods
    - Add input validation
    - _Requirements: 1.1, 1.2, 1.3, 1.4_

  - [x] 3.2 Create product HTTP handlers
    - Implement GET /api/products (list all)
    - Implement GET /api/products/:id (get by ID)
    - Implement GET /api/products/search?q=query (search)
    - Add error handling and response formatting
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 5.1, 5.2, 5.3, 5.4, 5.6_

  - [x] 3.3 Write property test for product search matching
    - **Property 1: Product Search Returns Matching Results**
    - **Validates: Requirements 1.2**

  - [x] 3.4 Write property test for invalid product ID error
    - **Property 3: Invalid Product ID Returns Error**
    - **Validates: Requirements 1.4**

  - [x] 3.5 Write unit tests for product handlers
    - Test successful product listing
    - Test product retrieval with valid ID
    - Test product search with various queries
    - Test error responses for invalid IDs
    - _Requirements: 1.1, 1.2, 1.3, 1.4_

- [ ] 4. Implement customer service and handlers
  - [x] 4.1 Create CustomerService with business logic
    - Implement GetCustomer, ListCustomers, SearchCustomers methods
    - Add input validation
    - _Requirements: 2.1, 2.2, 2.3, 2.4_

  - [x] 4.2 Create customer HTTP handlers
    - Implement GET /api/customers (list all)
    - Implement GET /api/customers/:id (get by ID)
    - Implement GET /api/customers/search?q=query (search)
    - Add error handling and response formatting
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 5.1, 5.2, 5.3, 5.4, 5.6_

  - [x] 4.3 Write property test for customer search matching
    - **Property 4: Customer Search Returns Matching Results**
    - **Validates: Requirements 2.2**

  - [x] 4.4 Write property test for invalid customer ID error
    - **Property 6: Invalid Customer ID Returns Error**
    - **Validates: Requirements 2.4**

  - [x] 4.5 Write unit tests for customer handlers
    - Test successful customer listing
    - Test customer retrieval with valid ID
    - Test customer search with various queries
    - Test error responses for invalid IDs
    - _Requirements: 2.1, 2.2, 2.3, 2.4_

- [x] 5. Checkpoint - Ensure all tests pass
  - Run all tests and verify they pass
  - Check code coverage meets minimum 80% threshold
  - Ask the user if questions arise

- [ ] 6. Implement order service and handlers
  - [x] 6.1 Create OrderService with business logic
    - Implement CreateOrder with validation (customer exists, products exist, sufficient stock)
    - Implement GetOrder, ListOrders, GetCustomerOrders methods
    - Add stock update logic for order creation
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8_

  - [x] 6.2 Create order HTTP handlers
    - Implement POST /api/orders (create order)
    - Implement GET /api/orders (list all)
    - Implement GET /api/orders/:id (get by ID)
    - Implement GET /api/customers/:id/orders (get customer orders)
    - Add error handling and response formatting
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 5.1, 5.2, 5.3, 5.4, 5.6_

  - [x] 6.3 Write property test for valid order creation generates unique ID
    - **Property 7: Valid Order Creation Generates Unique ID**
    - **Validates: Requirements 3.2**

  - [x] 6.4 Write property test for invalid customer/product ID error
    - **Property 8: Invalid Customer or Product ID in Order Returns Error**
    - **Validates: Requirements 3.3**

  - [x] 6.5 Write property test for insufficient stock prevention
    - **Property 9: Insufficient Stock Prevents Order Creation**
    - **Validates: Requirements 3.4**

  - [x] 6.6 Write property test for order creation updates stock
    - **Property 12: Order Creation Updates Stock**
    - **Validates: Requirements 3.8**

  - [x] 6.7 Write property test for invalid order ID error
    - **Property 11: Invalid Order ID Returns Error**
    - **Validates: Requirements 3.7**

  - [x] 6.8 Write property test for customer purchase history completeness
    - **Property 14: Customer Purchase History Completeness**
    - **Validates: Requirements 4.4**

  - [x] 6.9 Write unit tests for order handlers
    - Test successful order creation
    - Test order listing
    - Test order retrieval with valid ID
    - Test customer order history
    - Test error cases (invalid customer, invalid product, insufficient stock)
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8_

- [ ] 7. Implement analytics service and handlers
  - [x] 7.1 Create AnalyticsService with business logic
    - Implement GetSalesStats (total orders, revenue, average order value)
    - Implement GetTopProducts (ranked by quantity sold)
    - Implement GetTotalRevenue
    - _Requirements: 4.1, 4.2, 4.3_

  - [x] 7.2 Create analytics HTTP handlers
    - Implement GET /api/analytics/stats (sales statistics)
    - Implement GET /api/analytics/top-products (top-selling products)
    - Implement GET /api/analytics/revenue (total revenue)
    - Add error handling and response formatting
    - _Requirements: 4.1, 4.2, 4.3, 5.1, 5.2, 5.3, 5.6_

  - [x] 7.3 Write property test for top products ranking
    - **Property 13: Top Products Ranked by Quantity Sold**
    - **Validates: Requirements 4.3**

  - [x] 7.4 Write unit tests for analytics handlers
    - Test sales statistics calculation
    - Test top products ranking
    - Test total revenue calculation
    - _Requirements: 4.1, 4.2, 4.3_

- [x] 8. Checkpoint - Ensure all tests pass
  - Run all tests and verify they pass
  - Test all REST endpoints manually or with integration tests
  - Ask the user if questions arise

- [ ] 9. Implement Gemini AI integration
  - [x] 9.1 Create GeminiService with function calling orchestration
    - Initialize Gemini AI client with API key from environment variable
    - Define function declarations for all API operations
    - Implement ProcessChatMessage method with function call handling loop
    - Implement session management with in-memory session store
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.7, 8.5_

  - [x] 9.2 Register function handlers for all operations
    - Create function handler map linking function names to service methods
    - Implement handlers for: list_products, search_products, get_product
    - Implement handlers for: list_customers, search_customers, get_customer
    - Implement handlers for: create_order, get_order, list_orders, get_customer_orders
    - Implement handlers for: get_sales_stats, get_top_products, get_total_revenue
    - _Requirements: 6.3, 6.5_

  - [x] 9.3 Create chatbot HTTP handler
    - Implement POST /api/chat endpoint
    - Validate ChatRequest (message required)
    - Generate or reuse session ID
    - Call GeminiService.ProcessChatMessage
    - Return ChatResponse with message and session ID
    - _Requirements: 6.1, 6.2, 6.4, 5.1, 5.2, 5.3, 5.6_

  - [x] 9.4 Write property test for function call execution
    - **Property 19: Function Calls Are Executed Correctly**
    - **Validates: Requirements 6.3**

  - [x] 9.5 Write property test for function execution error reporting
    - **Property 20: Function Execution Errors Are Reported**
    - **Validates: Requirements 6.6**

  - [x] 9.6 Write property test for session context preservation
    - **Property 21: Session Context Preservation**
    - **Validates: Requirements 6.7**

  - [x] 9.7 Write unit tests for Gemini integration
    - Test chatbot endpoint with valid message
    - Test session ID generation and reuse
    - Test function call execution (using mocked Gemini client)
    - Test error handling when Gemini AI is unavailable
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.6, 6.7_

- [ ] 10. Implement validation and error handling
  - [x] 10.1 Add comprehensive input validation
    - Validate JSON parsing in all handlers
    - Validate required fields in all request structs
    - Validate data types and formats (email, positive numbers)
    - Validate business rules (stock availability, valid IDs)
    - _Requirements: 5.7, 7.1, 7.2, 7.4, 7.5_

  - [x] 10.2 Implement error response formatting
    - Create ErrorResponse struct
    - Implement consistent error response format across all handlers
    - Add descriptive error messages for all validation failures
    - _Requirements: 5.4, 7.1, 7.2, 7.5_

  - [x] 10.3 Write property test for malformed JSON error
    - **Property 22: Malformed JSON Returns 400 Error**
    - **Validates: Requirements 7.1**

  - [x] 10.4 Write property test for missing required fields error
    - **Property 23: Missing Required Fields Returns 400 Error**
    - **Validates: Requirements 7.2**

  - [x] 10.5 Write property test for type mismatch errors
    - **Property 24: Type Mismatches Return Validation Errors**
    - **Validates: Requirements 7.4**

  - [x] 10.6 Write property test for business rule violation errors
    - **Property 25: Business Rule Violations Return Descriptive Errors**
    - **Validates: Requirements 7.5**

  - [x] 10.7 Write property test for client error status codes
    - **Property 16: Client Errors Return 4xx Status Codes**
    - **Validates: Requirements 5.4**

  - [x] 10.8 Write property test for JSON round trip
    - **Property 17: JSON Round Trip**
    - **Validates: Requirements 5.6**

  - [x] 10.9 Write property test for invalid data validation
    - **Property 18: Invalid Data Returns Validation Errors**
    - **Validates: Requirements 5.7**

- [ ] 11. Implement concurrent access safety
  - [x] 11.1 Add thread-safe operations to Store
    - Verify all Store methods use sync.RWMutex correctly
    - Use RLock for read operations, Lock for write operations
    - Ensure stock updates are atomic during order creation
    - _Requirements: 9.1, 9.2, 9.3_

  - [x] 11.2 Write property test for concurrent data modification integrity
    - **Property 26: Concurrent Data Modifications Maintain Integrity**
    - **Validates: Requirements 9.1**

  - [x] 11.3 Write property test for concurrent order creation stock updates
    - **Property 27: Concurrent Order Creation Updates Stock Correctly**
    - **Validates: Requirements 9.2**

  - [x] 11.4 Write unit tests for concurrent access
    - Test concurrent product reads
    - Test concurrent order creations for same product
    - Test concurrent customer reads and order writes
    - _Requirements: 9.1, 9.2_

- [x] 12. Checkpoint - Ensure all tests pass
  - Run all tests including property tests and concurrent tests
  - Verify code coverage meets minimum 80% threshold
  - Ask the user if questions arise

- [ ] 13. Wire everything together and finalize
  - [x] 13.1 Complete main.go with server initialization
    - Initialize Store with sample data
    - Initialize all services (Product, Customer, Order, Analytics, Gemini)
    - Register all routes with Gin router
    - Add middleware (logging, error recovery, CORS)
    - Verify Gemini AI credentials on startup
    - Start HTTP server on configurable port
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_

  - [x] 13.2 Add configuration management
    - Read Gemini API key from environment variable (GEMINI_API_KEY)
    - Read server port from environment variable (PORT, default: 8080)
    - Add logging configuration
    - _Requirements: 8.5_

  - [x] 13.3 Create README.md with setup and usage instructions
    - Document prerequisites (Go version, Gemini API key)
    - Document how to run the application
    - Document API endpoints with examples
    - Document chatbot usage examples
    - _Requirements: All_

  - [x] 13.4 Write integration tests
    - Test end-to-end HTTP flows for all endpoints
    - Test chatbot conversation flows
    - Test error handling across the stack
    - _Requirements: All_

- [x] 14. Final checkpoint - Complete testing and verification
  - Run all tests (unit, property, integration)
  - Verify all requirements are met
  - Test the application manually with sample requests
  - Test chatbot with natural language queries
  - Ensure all tests pass, ask the user if questions arise

## Notes

- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
- The implementation follows a bottom-up approach: models → store → services → handlers → integration
