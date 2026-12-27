package chat

import (
	"context"
	"errors"
	"strings"
)

const systemInstruction = "You are OrderDesk AI, a concise and helpful e-commerce support assistant."

var geminiClient *GeminClient

func ConfigureChatService(apiKey string, model string) {
	geminiClient = NewGeminiClient(apiKey, model)
}

func ChatService(ctx context.Context, messages []ChatMessage) (string, error) {
	if geminiClient == nil {
		return "", errors.New("chat service has not been configured")
	}

	contents := make([]GeminiContent, 0, len(messages))

	for _, message := range messages {
		if strings.TrimSpace(message.Text) == "" {
			return "", errors.New("conversation messages cannot be empty")
		}

		role := message.Role
		if role == "assistant" {
			role = "model"
		}

		contents = append(contents, GeminiContent{
			Role: role,
			Parts: []GeminiPart{
				{Text: message.Text},
			},
		})
	}

	request := GeminiRequest{
		SystemInstruction: &GeminiContent{
			Role: "system",
			Parts: []GeminiPart{
				{Text: systemInstruction},
			},
		},
		Contents: contents,
	}

	return geminiClient.GenerateContent(ctx, request)
}
