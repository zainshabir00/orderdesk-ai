package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type GeminClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewGeminiClient(apiKey string, model string) *GeminClient {
	return &GeminClient{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

func (client *GeminClient) GenerateContent(
	ctx context.Context,
	request GeminiRequest,
) (string, error) {
	// Serialize/encode the strongly typed request into the JSON format required by Gemini's HTTP API.
	body, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("encode Gemini request: %w", err)
	}

	// Create the Gemini generateContent endpoint URL for the configured model.
	endpoint := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent",
		client.model,
	)

	// Build the HTTP request with the original context so that cancellation signals propagate to Gemini.
	httpRequest, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("create Gemini request: %w", err)
	}

	// Set the required headers for Gemini's API, including the API key and content type.
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("x-goog-api-key", client.apiKey)

	// Send the request to Gemini and handle any network or HTTP-level errors.
	response, err := client.httpClient.Do(httpRequest)
	if err != nil {
		return "", fmt.Errorf("send Gemini request: %w", err)
	}
	// Ensure the response body is closed after reading, to prevent resource leaks.
	defer response.Body.Close()

	// Check the HTTP status code to determine if the request was successful or if an error occurred.
	if response.StatusCode != http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("Gemini returned status %d", response.StatusCode)
	}

	// Decode the JSON response from Gemini into the strongly typed GeminiResponse struct,
	// limiting the size of the response body to prevent excessive memory usage.
	var result GeminiResponse
	err = json.NewDecoder(io.LimitReader(response.Body, 4<<20)).
		Decode(&result)
	if err != nil {
		return "", fmt.Errorf("decode Gemini response: %w", err)
	}

	// Validate that the response contains at least one candidate and one part of the text,
	// returning an error if the expected structure is not present.
	if len(result.Candidates) == 0 ||
		len(result.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("Gemini returned no reply text")
	}

	// Trim whitespace from the reply text and check if it is empty,
	// returning an error if the reply is unexpectedly empty.
	reply := strings.TrimSpace(result.Candidates[0].Content.Parts[0].Text)
	if reply == "" {
		return "", fmt.Errorf("Gemini returned empty reply text")
	}

	return reply, nil
}
