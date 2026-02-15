package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/generative-ai-go/genai"
	"golang.org/x/time/rate"
	"google.golang.org/api/option"
)

var (
	ErrEmptyMessage      = errors.New("message cannot be empty")
	ErrGeminiUnavailable = errors.New("Gemini AI service is unavailable")
	ErrFunctionNotFound  = errors.New("function handler not found")
	ErrRateLimitExceeded = errors.New("rate limit exceeded, please try again later")
)

// FunctionHandler is a function that executes a tool call
type FunctionHandler func(args map[string]interface{}) (interface{}, error)

// GeminiServiceInterface defines the interface for Gemini AI integration
type GeminiServiceInterface interface {
	ProcessChatMessage(message string, sessionID string) (string, string, error)
	RegisterFunctionHandlers(handlers map[string]FunctionHandler)
	Close() error
}

// Session represents a chat session with conversation history
type Session struct {
	ID       string
	History  []*genai.Content
	LastUsed time.Time
	mu       sync.RWMutex
}

// SessionManager manages chat sessions
type SessionManager struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

// NewSessionManager creates a new SessionManager
func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*Session),
	}
}

// GetOrCreateSession retrieves an existing session or creates a new one
func (sm *SessionManager) GetOrCreateSession(sessionID string) *Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Clean up expired sessions (older than 30 minutes)
	sm.cleanupExpiredSessions()

	// If sessionID is empty, generate a new one
	if sessionID == "" {
		sessionID = generateSessionID()
	}

	// Get or create session
	session, exists := sm.sessions[sessionID]
	if !exists {
		session = &Session{
			ID:       sessionID,
			History:  make([]*genai.Content, 0),
			LastUsed: time.Now(),
		}
		sm.sessions[sessionID] = session
	}

	session.LastUsed = time.Now()
	return session
}

// cleanupExpiredSessions removes sessions older than 30 minutes
func (sm *SessionManager) cleanupExpiredSessions() {
	now := time.Now()
	for id, session := range sm.sessions {
		if now.Sub(session.LastUsed) > 30*time.Minute {
			delete(sm.sessions, id)
		}
	}
}

// GeminiService handles Gemini AI integration with function calling
type GeminiService struct {
	client           *genai.Client
	model            *genai.GenerativeModel
	functionHandlers map[string]FunctionHandler
	sessionManager   *SessionManager
	rateLimiter      *rate.Limiter
	mu               sync.RWMutex
}

// NewGeminiService creates a new GeminiService
func NewGeminiService(apiKey string) (*GeminiService, error) {
	if apiKey == "" {
		return nil, ErrGeminiUnavailable
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	model := client.GenerativeModel("gemini-2.5-pro")
	
	// Set system instruction to respond in the same language as the user's question
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{
			genai.Text("You are a helpful AI assistant for an e-commerce system. You have access to functions to manage products, customers, orders, and analytics. Always respond in the same language as the user's question. If the user asks in Portuguese, respond in Portuguese. If they ask in English, respond in English. Maintain a friendly and professional tone."),
		},
	}
	
	// Configure model
	model.SetTemperature(0.7)
	model.SetTopP(0.95)
	model.SetTopK(40)
	model.SetMaxOutputTokens(2048)

	// Define function declarations
	model.Tools = []*genai.Tool{
		{
			FunctionDeclarations: getFunctionDeclarations(),
		},
	}

	// Create rate limiter: 10 requests per minute (adjust as needed)
	// rate.Limit(10.0/60.0) = 10 requests per 60 seconds
	// Burst of 5 allows short bursts of requests
	rateLimiter := rate.NewLimiter(rate.Limit(10.0/60.0), 5)

	return &GeminiService{
		client:           client,
		model:            model,
		functionHandlers: make(map[string]FunctionHandler),
		sessionManager:   NewSessionManager(),
		rateLimiter:      rateLimiter,
	}, nil
}

// RegisterFunctionHandlers registers function handlers for function calling
func (gs *GeminiService) RegisterFunctionHandlers(handlers map[string]FunctionHandler) {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	for name, handler := range handlers {
		gs.functionHandlers[name] = handler
	}
}

// ProcessChatMessage processes a chat message with function calling support
func (gs *GeminiService) ProcessChatMessage(message string, sessionID string) (string, string, error) {
	if message == "" {
		return "", "", ErrEmptyMessage
	}

	// Check rate limit before processing
	if !gs.rateLimiter.Allow() {
		return "", "", ErrRateLimitExceeded
	}

	// Get or create session
	session := gs.sessionManager.GetOrCreateSession(sessionID)
	
	session.mu.Lock()
	defer session.mu.Unlock()

	ctx := context.Background()

	// Start chat with history
	chat := gs.model.StartChat()
	chat.History = session.History

	// Send user message
	resp, err := chat.SendMessage(ctx, genai.Text(message))
	if err != nil {
		return "", session.ID, fmt.Errorf("failed to send message to Gemini: %w", err)
	}

	// Process function calls in a loop until we get a text response
	maxIterations := 10
	iteration := 0

	for iteration < maxIterations {
		iteration++

		// Check if response contains function calls
		if len(resp.Candidates) == 0 {
			return "", session.ID, errors.New("no response from Gemini")
		}

		candidate := resp.Candidates[0]
		if candidate.Content == nil {
			return "", session.ID, errors.New("empty response from Gemini")
		}

		// Check for function calls
		hasFunctionCalls := false
		var functionResponses []genai.Part

		for _, part := range candidate.Content.Parts {
			if fc, ok := part.(genai.FunctionCall); ok {
				hasFunctionCalls = true

				// Execute function call
				result, err := gs.executeFunctionCall(fc.Name, fc.Args)
				if err != nil {
					// Report error to Gemini
					functionResponses = append(functionResponses, genai.FunctionResponse{
						Name: fc.Name,
						Response: map[string]interface{}{
							"error": err.Error(),
						},
					})
				} else {
					// Return successful result
					functionResponses = append(functionResponses, genai.FunctionResponse{
						Name:     fc.Name,
						Response: result,
					})
				}
			}
		}

		// If no function calls, extract text response
		if !hasFunctionCalls {
			var textResponse string
			for _, part := range candidate.Content.Parts {
				if txt, ok := part.(genai.Text); ok {
					textResponse += string(txt)
				}
			}

			// Update session history
			session.History = chat.History
			session.LastUsed = time.Now()

			return textResponse, session.ID, nil
		}

		// Send function responses back to Gemini
		resp, err = chat.SendMessage(ctx, functionResponses...)
		if err != nil {
			return "", session.ID, fmt.Errorf("failed to send function responses to Gemini: %w", err)
		}
	}

	return "", session.ID, errors.New("exceeded maximum function call iterations")
}

// executeFunctionCall executes a registered function handler
func (gs *GeminiService) executeFunctionCall(name string, args map[string]interface{}) (map[string]interface{}, error) {
	gs.mu.RLock()
	handler, exists := gs.functionHandlers[name]
	gs.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrFunctionNotFound, name)
	}

	// Execute handler
	result, err := handler(args)
	if err != nil {
		fmt.Printf("Function call error for %s: %v\n", name, err)
		return nil, err
	}

	// Convert result to map[string]interface{} using JSON marshaling
	// This ensures all types are properly converted to JSON-compatible types
	jsonData, err := json.Marshal(result)
	if err != nil {
		fmt.Printf("Failed to marshal function result for %s: %v\n", name, err)
		return nil, fmt.Errorf("failed to marshal function result: %w", err)
	}

	// For arrays, wrap in a map with "items" key
	// For objects, unmarshal directly
	var resultMap map[string]interface{}
	
	// Try to unmarshal as map first
	if err := json.Unmarshal(jsonData, &resultMap); err != nil {
		// If it fails, it's probably an array, so wrap it
		var resultArray []interface{}
		if err := json.Unmarshal(jsonData, &resultArray); err != nil {
			return nil, fmt.Errorf("failed to unmarshal function result: %w", err)
		}
		resultMap = map[string]interface{}{
			"items": resultArray,
		}
	}

	return resultMap, nil
}

// Close closes the Gemini client
func (gs *GeminiService) Close() error {
	if gs.client != nil {
		return gs.client.Close()
	}
	return nil
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	return fmt.Sprintf("session-%d", time.Now().UnixNano())
}

// getFunctionDeclarations returns all function declarations for Gemini AI
func getFunctionDeclarations() []*genai.FunctionDeclaration {
	return []*genai.FunctionDeclaration{
		{
			Name:        "list_products",
			Description: "Lists all available products in the inventory",
			Parameters: &genai.Schema{
				Type:       genai.TypeObject,
				Properties: map[string]*genai.Schema{},
			},
		},
		{
			Name:        "search_products",
			Description: "Searches for products by name, description, or category",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"query": {
						Type:        genai.TypeString,
						Description: "Search query to match against product name, description, or category",
					},
				},
				Required: []string{"query"},
			},
		},
		{
			Name:        "get_product",
			Description: "Gets detailed information about a specific product by ID",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"product_id": {
						Type:        genai.TypeString,
						Description: "The unique identifier of the product",
					},
				},
				Required: []string{"product_id"},
			},
		},
		{
			Name:        "list_customers",
			Description: "Lists all customers in the system",
			Parameters: &genai.Schema{
				Type:       genai.TypeObject,
				Properties: map[string]*genai.Schema{},
			},
		},
		{
			Name:        "search_customers",
			Description: "Searches for customers by name, email, or phone",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"query": {
						Type:        genai.TypeString,
						Description: "Search query to match against customer name, email, or phone",
					},
				},
				Required: []string{"query"},
			},
		},
		{
			Name:        "get_customer",
			Description: "Gets detailed information about a specific customer by ID",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"customer_id": {
						Type:        genai.TypeString,
						Description: "The unique identifier of the customer",
					},
				},
				Required: []string{"customer_id"},
			},
		},
		{
			Name:        "create_order",
			Description: "Creates a new order for a customer with specified products and quantities",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"customer_id": {
						Type:        genai.TypeString,
						Description: "The unique identifier of the customer placing the order",
					},
					"items": {
						Type: genai.TypeArray,
						Items: &genai.Schema{
							Type: genai.TypeObject,
							Properties: map[string]*genai.Schema{
								"product_id": {
									Type:        genai.TypeString,
									Description: "The unique identifier of the product",
								},
								"quantity": {
									Type:        genai.TypeInteger,
									Description: "The quantity of the product to order",
								},
							},
							Required: []string{"product_id", "quantity"},
						},
						Description: "List of products and quantities to order",
					},
				},
				Required: []string{"customer_id", "items"},
			},
		},
		{
			Name:        "get_order",
			Description: "Gets detailed information about a specific order by ID",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"order_id": {
						Type:        genai.TypeString,
						Description: "The unique identifier of the order",
					},
				},
				Required: []string{"order_id"},
			},
		},
		{
			Name:        "list_orders",
			Description: "Lists all orders in the system",
			Parameters: &genai.Schema{
				Type:       genai.TypeObject,
				Properties: map[string]*genai.Schema{},
			},
		},
		{
			Name:        "get_customer_orders",
			Description: "Gets all orders for a specific customer",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"customer_id": {
						Type:        genai.TypeString,
						Description: "The unique identifier of the customer",
					},
				},
				Required: []string{"customer_id"},
			},
		},
		{
			Name:        "get_sales_stats",
			Description: "Gets sales statistics including total orders, revenue, and average order value",
			Parameters: &genai.Schema{
				Type:       genai.TypeObject,
				Properties: map[string]*genai.Schema{},
			},
		},
		{
			Name:        "get_top_products",
			Description: "Gets the top-selling products ranked by quantity sold",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"limit": {
						Type:        genai.TypeInteger,
						Description: "Maximum number of products to return (default: 10)",
					},
				},
			},
		},
		{
			Name:        "get_total_revenue",
			Description: "Gets the total revenue from all orders",
			Parameters: &genai.Schema{
				Type:       genai.TypeObject,
				Properties: map[string]*genai.Schema{},
			},
		},
	}
}
