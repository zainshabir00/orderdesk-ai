package chat

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ChatHandler(c *gin.Context) {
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

	reply, err := ChatService(c.Request.Context(), req.Messages)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to get a reply from the AI service."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"reply": reply})
}
