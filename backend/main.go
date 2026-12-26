package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type ChatRequest struct {
	Messages []chatMessage `json:"messages" binding:"required,min=1,dive"`
}

type chatMessage struct {
	Role string `json:"role" binding:"required,oneof=user assistant"`
	Text string `json:"text" binding:"required"`
}

// geminiRequest represents the request body expected by the Gemini API.
type geminiRequest struct {
	SystemInstruction *geminiContent  `json:"system_instruction,omitempty"`
	Contents          []geminiContent `json:"contents"`
}

// geminiContent represents one message in a Gemini conversation.
type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

// geminiPart contains one text value from a Gemini request or response.
type geminiPart struct {
	Text string `json:"text"`
}

// geminiResponse contains only the response fields needed to extract the model's reply.
type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func main() {
	// Load local configuration from .env while allowing existing system variables to remain available.
	_ = godotenv.Load()

	// Stop startup when the service cannot authenticate with the Gemini API.
	if os.Getenv("GEMINI_API_KEY") == "" {
		log.Fatal("GEMINI_API_KEY is not set in the environment variables")
	}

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
	router.POST("/api/chat", chatHandler)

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

func chatHandler(c *gin.Context) {
	var req ChatRequest

	// Validate and decode the JSON request before contacting the external API.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please provide valid conversation messages in the request body."})
		return
	}

	for _, message := range req.Messages {
		if message.Text == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Conversation messages cannot be empty."})
			return
		}
	}

	// Read credentials and model selection at request time so environment changes are visible.
	apiKey := os.Getenv("GEMINI_API_KEY")
	model := os.Getenv("GEMINI_MODEL")

	// Refuse to build an API request when required configuration is missing.
	if apiKey == "" || model == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "API key or model is not set in the environment variables."})
		return
	}

	// Include the system instruction and full conversation history in Gemini's payload.
	contents := make([]geminiContent, 0, len(req.Messages))
	for _, message := range req.Messages {
		contents = append(contents, geminiContent{
			Role: message.Role,
			Parts: []geminiPart{
				{Text: message.Text},
			},
		})
	}

	payload := geminiRequest{
		SystemInstruction: &geminiContent{
			Role: "system",
			Parts: []geminiPart{
				{Text: "You are OrderDesk AI, a concise and helpful e-commerce support assistant."},
			},
		},
		Contents: contents,
	}

	// Serialize the strongly typed payload into the JSON format required by HTTP.
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encode request payload."})
		return
	}

	// Build the Gemini generateContent endpoint for the configured model.
	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent",
		model,
	)

	// Limit how long the service will wait for the external AI provider.
	client := &http.Client{Timeout: 90 * time.Second}
	httpReq, err := http.NewRequestWithContext(
		c.Request.Context(),
		http.MethodPost,
		url,
		bytes.NewBuffer(bodyBytes),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request to AI."})
		return
	}

	// Tell Gemini that the request and response use JSON.
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", apiKey)

	// Send the request and keep the original client context for cancellation support.
	resp, err := client.Do(httpReq)
	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error":   "Failed to communicate with AI.",
				"details": err.Error(),
			},
		)
		return
	}
	defer resp.Body.Close()

	// Buffer the provider response before checking status or decoding it.
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response from AI."})
		return
	}

	// Treat provider errors as a backend failure rather than forwarding raw upstream details.
	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusBadGateway, gin.H{
			"error":   "AI service returned an error.",
			"status":  resp.StatusCode,
			"details": string(respBytes), // testing ke baad hata sakte hain
		})
		return
	}

	// Decode the provider response into the fields needed by this endpoint.
	var gemResp geminiResponse
	if err := json.Unmarshal(respBytes, &gemResp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode response from AI."})
		return
	}

	// Ensure Gemini returned at least one candidate containing text.
	if len(gemResp.Candidates) == 0 || len(gemResp.Candidates[0].Content.Parts) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI response is empty."})
		return
	}

	// The first candidate and text part form the concise reply sent to the frontend.
	reply := gemResp.Candidates[0].Content.Parts[0].Text

	c.JSON(http.StatusOK, gin.H{"reply": reply})
}
