package main

import (
	"log"
	"os"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/handlers"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Get configuration from environment variables
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey == "" {
		log.Println("Warning: GEMINI_API_KEY not set. Chatbot functionality will be unavailable.")
	}

	// Initialize store with sample data
	dataStore := store.NewStore()
	log.Println("Initialized in-memory store with sample data")

	// Initialize services
	productService := services.NewProductService(dataStore)
	customerService := services.NewCustomerService(dataStore)
	orderService := services.NewOrderService(dataStore)
	analyticsService := services.NewAnalyticsService(dataStore)

	// Initialize Gemini service if API key is available
	var geminiService *services.GeminiService
	var chatbotHandler *handlers.ChatbotHandler
	
	if geminiAPIKey != "" {
		var err error
		geminiService, err = services.NewGeminiService(geminiAPIKey)
		if err != nil {
			log.Printf("Warning: Failed to initialize Gemini service: %v", err)
		} else {
			// Register function handlers
			functionHandlers := services.CreateFunctionHandlers(
				productService,
				customerService,
				orderService,
				analyticsService,
			)
			geminiService.RegisterFunctionHandlers(functionHandlers)
			
			// Initialize chatbot handler
			chatbotHandler = handlers.NewChatbotHandler(geminiService)
			log.Println("Gemini AI service initialized successfully")
		}
	}

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productService)
	customerHandler := handlers.NewCustomerHandler(customerService)
	orderHandler := handlers.NewOrderHandler(orderService)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)

	// Initialize Gin router with default middleware (Logger and Recovery)
	router := gin.Default()

	// Add CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// Register API routes
	api := router.Group("/api")
	{
		handlers.RegisterProductRoutes(api, productHandler)
		handlers.RegisterCustomerRoutes(api, customerHandler)
		handlers.RegisterOrderRoutes(api, orderHandler, customerHandler)
		handlers.RegisterAnalyticsRoutes(api, analyticsHandler)
		
		// Register chatbot routes if available
		if chatbotHandler != nil {
			handlers.RegisterChatbotRoutes(api, chatbotHandler)
		}
	}

	log.Printf("Starting Go Function Calling AI on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
