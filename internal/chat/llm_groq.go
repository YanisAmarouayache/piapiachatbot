package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type GroqClient struct {
	APIKey string
	Model  string
	Client *http.Client
}

func (g *GroqClient) Reply(ctx context.Context, userText string) (string, error) {
	if strings.TrimSpace(g.APIKey) == "" || strings.TrimSpace(g.Model) == "" {
		return "", errors.New("groq not configured")
	}
	if g.Client == nil {
		g.Client = &http.Client{Timeout: 12 * time.Second}
	}

	payload := map[string]any{
		"model": g.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are a concise hotel receptionist assistant. Reply in the guest language (French by default). No markdown."},
			{"role": "user", "content": userText},
		},
		"temperature": 0.3,
		"max_tokens": 180,
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", errors.New("no choices")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}
