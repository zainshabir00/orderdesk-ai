package main

import (
	"log"
	"net/http"
	"orderdesk-ai/backend/chat"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load local configuration from .env while allowing existing system variables to remain available.
	_ = godotenv.Load()

	apiKey := os.Getenv("GEMINI_API_KEY")
	model := os.Getenv("GEMINI_MODEL")

	// Stop the application if the required Gemini API key or model name is not provided.
	if apiKey == "" || model == "" {
		log.Fatal("GEMINI_API_KEY and GEMINI_MODEL must be set in the environment variables")
	}

	chat.ConfigureChatService(apiKey, model)

	db, err := openDatabase()
	if err != nil {
		log.Fatalf("MySQL connection failed: %v", err)
	}
	defer db.Close()
	log.Println("Connected to MySQL")

	// Gin provides the HTTP router, while corsMiddleware permits browser requests from the frontend.
	router := gin.Default()
	router.Use(corsMiddleware())

	// Report service availability without requiring external dependencies.
	router.GET("/health", func(c *gin.Context) {
		if err := db.PingContext(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "database": "disconnected"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "connected"})
	})

	// Route chat messages to the handler that communicates with Gemini.
	router.POST("/api/chat", chat.ChatHandler)

	// Configure the HTTP server's network address and request/response timeout limits.
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	// Run until shutdown or an unexpected server error occurs.
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Allow frontend clients to make supported cross-origin requests.
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle browser preflight requests before any route-specific handler runs.
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		// Continue processing normal GET and POST requests.
		c.Next()
	}
}
