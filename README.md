# Go Function Calling AI

A RESTful API for managing products, customers, and orders with an AI-powered chatbot interface using Google's Gemini AI with function calling capabilities.

## Features

- **Product Management**: List, search, and retrieve product information
- **Customer Management**: Manage customer data and search capabilities
- **Order Management**: Create orders with automatic stock management and validation
- **Sales Analytics**: Get sales statistics, top-selling products, and revenue data
- **AI Chatbot**: Natural language interface powered by Gemini AI with function calling
- **Thread-Safe**: Concurrent access support with proper synchronization
- **Comprehensive Testing**: Unit tests and property-based tests with 80%+ coverage

## Prerequisites

- Go 1.21 or higher
- Google Gemini API key (for chatbot functionality)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd go-function-calling-ai
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
export GEMINI_API_KEY="your-gemini-api-key-here"
export PORT="8080"  # Optional, defaults to 8080
```

## Running the Application

Start the server:
```bash
go run main.go
```

The API will be available at `http://localhost:8080`

## API Endpoints

### Products

- `GET /api/products` - List all products
- `GET /api/products/:id` - Get product by ID
- `GET /api/products/search?q=query` - Search products

### Customers

- `GET /api/customers` - List all customers
- `GET /api/customers/:id` - Get customer by ID
- `GET /api/customers/search?q=query` - Search customers

### Orders

- `POST /api/orders` - Create a new order
- `GET /api/orders` - List all orders
- `GET /api/orders/:id` - Get order by ID
- `GET /api/customers/:id/orders` - Get customer's order history

### Analytics

- `GET /api/analytics/stats` - Get sales statistics
- `GET /api/analytics/top-products` - Get top-selling products
- `GET /api/analytics/revenue` - Get total revenue

### Chatbot

- `POST /api/chat` - Send a message to the AI chatbot

### Health Check

- `GET /health` - Check API health status

## Usage Examples

### List Products
```bash
curl http://localhost:8080/api/products
```

### Search Products
```bash
curl "http://localhost:8080/api/products/search?q=laptop"
```

### Create Order
```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "cust-1",
    "items": [
      {"product_id": "prod-1", "quantity": 1}
    ]
  }'
```

### Get Sales Statistics
```bash
curl http://localhost:8080/api/analytics/stats
```

### Chat with AI Assistant
```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "What are the top selling products?",
    "session_id": "optional-session-id"
  }'
```

## Chatbot Usage Examples

The AI chatbot can understand natural language queries and execute operations:

**Example queries:**
- "Show me all products"
- "Search for laptops"
- "What are the top selling products?"
- "Create an order for customer cust-1 with product prod-2, quantity 2"
- "Show me John Doe's order history"
- "What's the total revenue?"

The chatbot maintains conversation context within sessions for a more natural interaction.

## Testing

Run all tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

Run tests with race detection:
```bash
go test -race ./...
```

Generate coverage report:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Project Structure

```
.
├── main.go                 # Application entry point
├── internal/
│   ├── models/            # Data models
│   ├── store/             # In-memory data store
│   ├── services/          # Business logic layer
│   └── handlers/          # HTTP handlers
├── go.mod                 # Go module definition
└── README.md             # This file
```

## Configuration

The application uses environment variables for configuration:

- `PORT` - Server port (default: 8080)
- `GEMINI_API_KEY` - Google Gemini API key (required for chatbot)

## Sample Data

The application initializes with sample data:
- 5 products (Laptop, Wireless Mouse, Office Chair, Desk Lamp, USB-C Cable)
- 5 customers
- 3 sample orders

## Error Handling

The API returns appropriate HTTP status codes:
- `200 OK` - Successful request
- `400 Bad Request` - Invalid input or validation error
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

Error responses include descriptive messages:
```json
{
  "error": "product not found"
}
```

## Concurrency

The application is designed for concurrent access:
- Thread-safe in-memory store with RWMutex
- Atomic stock updates during order creation
- Safe for multiple simultaneous requests

## License

MIT License
