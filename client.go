package llm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
	http    *http.Client
}

func NewFromEnv() (*Client, error) {
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("BRIEF_LLM_PROVIDER")))
	if provider == "" {
		return nil, errors.New("BRIEF_LLM_PROVIDER not set")
	}
	if provider != "openai_compatible" {
		return nil, fmt.Errorf("unsupported provider %q", provider)
	}

	base := strings.TrimSpace(os.Getenv("BRIEF_LLM_BASE_URL"))
	key := strings.TrimSpace(os.Getenv("BRIEF_LLM_API_KEY"))
	model := strings.TrimSpace(os.Getenv("BRIEF_LLM_MODEL"))

	if base == "" || key == "" || model == "" {
		return nil, errors.New("missing one of BRIEF_LLM_BASE_URL, BRIEF_LLM_API_KEY, BRIEF_LLM_MODEL")
	}

	timeout := 15 * time.Second
	return &Client{
		BaseURL: strings.TrimRight(base, "/"),
		APIKey:  key,
		Model:   model,
		Timeout: timeout,
		http:    &http.Client{Timeout: timeout},
	}, nil
}

func (c *Client) Generate(prompt string) (string, error) {
	if strings.TrimSpace(prompt) == "" {
		return "", errors.New("empty prompt")
	}

	reqBody := chatRequest{
		Model: c.Model,
		Messages: []chatMessage{
			{Role: "system", Content: "You produce concise, factual briefs."},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.2,
	}

	b, _ := json.Marshal(reqBody)

	url := c.BaseURL + "/chat/completions"
	req, err := http.NewRequest("POST", url, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return "", fmt.Errorf("llm status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var cr chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return "", err
	}
	if len(cr.Choices) == 0 {
		return "", errors.New("llm returned no choices")
	}

	return strings.TrimSpace(cr.Choices[0].Message.Content), nil
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}
