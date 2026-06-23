package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// OpenAIEndpoint is the chat completions URL. It is a variable (not a const) so
// tests can point the client at a local stub server.
var OpenAIEndpoint = "https://api.openai.com/v1/chat/completions"

// openAIClient is a minimal OpenAI chat-completions client.
type openAIClient struct {
	apiKey string
	model  string
	http   *http.Client
}

func newOpenAIClient(apiKey, model string) *openAIClient {
	return &openAIClient{
		apiKey: apiKey,
		model:  model,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string            `json:"model"`
	Messages       []chatMessage     `json:"messages"`
	Temperature    float64           `json:"temperature"`
	ResponseFormat map[string]string `json:"response_format,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// doChat performs one chat-completions call and returns the message content.
// Any transport, status, or decode error is returned to the caller.
func (c *openAIClient) doChat(ctx context.Context, reqBody chatRequest) (string, error) {
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, OpenAIEndpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("openai returned status %d: %s", resp.StatusCode, string(body))
	}

	var parsed chatResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("could not decode openai response: %w", err)
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("openai error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("openai returned no choices")
	}
	return parsed.Choices[0].Message.Content, nil
}

// generateReport asks the model for the structured report (strict JSON).
func (c *openAIClient) generateReport(ctx context.Context, analysis models.BatteryAnalysis, factors []models.RiskFactor) (models.AgentReport, error) {
	userPrompt, err := buildUserPrompt(analysis, factors)
	if err != nil {
		return models.AgentReport{}, err
	}

	content, err := c.doChat(ctx, chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature:    0.2,
		ResponseFormat: map[string]string{"type": "json_object"},
	})
	if err != nil {
		return models.AgentReport{}, err
	}

	var report models.AgentReport
	if err := json.Unmarshal([]byte(content), &report); err != nil {
		return models.AgentReport{}, fmt.Errorf("could not parse agent JSON content: %w", err)
	}
	return report, nil
}

// complete runs a single system+user chat turn and returns the plain-text reply.
func (c *openAIClient) complete(ctx context.Context, system, user string) (string, error) {
	return c.doChat(ctx, chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Temperature: 0.3,
	})
}
