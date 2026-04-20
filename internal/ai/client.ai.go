package ai

import (
	"aizen/internal/config"
	"bufio"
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

type Provider string

const (
	ProviderOpenRouter Provider="openrouter"
	ProviderOllama Provider="ollama"
)

type Client struct {
	APIKey     string
	Model      string
	HTTPClient *http.Client
	Provider Provider
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type requestBody struct {
	Model       string    `json:"model"`
	Messages    []message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
}

type responseBody struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}

func NewClient() *Client {
	return &Client{
		APIKey: config.App.APIKey,
		Model:  config.App.Model,
		HTTPClient: &http.Client{
			Timeout: 5*time.Minute,
		},
	}
}

func (c *Client) callOpenRouter(prompt string) (string, error) {
	if c.APIKey == "" {
		return "", errors.New("missing OPENROUTER_API_KEY")
	}

	reqBody := requestBody{
		Model: c.Model,
		Messages: []message{
			{
				Role:    "system",
				Content: "You are a strict productivity strategist. Be concise, sharp, and actionable.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.4,
		MaxTokens:   300,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(
		"POST",
		"https://openrouter.ai/api/v1/chat/completions",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "http://localhost")
	req.Header.Set("X-Title", "Aizen CLI")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", errors.New("AI request failed: " + string(body))
	}

	var result responseBody
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Choices) == 0 {
		return "", errors.New("no response from AI")
	}

	return result.Choices[0].Message.Content, nil
}

func (c *Client) askOllama(prompt string) (string, error) {
	url := "http://localhost:11434/api/generate"

	body := map[string]interface{}{
		"model":  "gemma2:2b",
		"prompt": prompt,
		"stream": false,
	}

	jsonData, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// var result map[string]interface{}
	// if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
	// 	return "", err
	// }

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var parsed struct {
		Response string `json:"response"`
		Error    string `json:"error"`
		Done     bool   `json:"done"`
	}

	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("invalid ollama json: %s", string(raw))
	}

	if parsed.Error != "" {
		return "", fmt.Errorf("ollama error: %s", parsed.Error)
	}

	if strings.TrimSpace(parsed.Response) == "" {
		return "", fmt.Errorf("empty ollama response: %s", string(raw))
	}

	return parsed.Response, nil
}

func (c *Client) askOllamaStream(prompt string) (string, error) {
	url := "http://localhost:11434/api/generate"

	body := map[string]interface{}{
		"model":  "gemma2:2b",
		"prompt": prompt,
		"stream": true,
	}

	jsonData, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// decoder := json.NewDecoder(resp.Body)
	scanner := bufio.NewScanner(resp.Body)
	var fullResponse strings.Builder

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var chunk struct {
			Response string `json:"response"`
			Done     bool   `json:"done"`
			Error    string `json:"error"`
		}

		if err := json.Unmarshal(line, &chunk); err != nil {
			continue 
		}

		if chunk.Error != "" {
			return fullResponse.String(), fmt.Errorf("ollama error: %s", chunk.Error)
		}

		// Print the chunk immediately
		fmt.Print(chunk.Response)
		
		// Force the terminal to render the output without waiting for a newline
		os.Stdout.Sync()

		fullResponse.WriteString(chunk.Response)

		if chunk.Done {
			break
		}
	}

	fmt.Println() // final newline

	if err := scanner.Err(); err != nil {
		return fullResponse.String(), err
	}

	return fullResponse.String(), nil
}


func (c *Client) AskLocal(userInput string) (string, error) {
	// 1. Read context
	context := ReadContext(40)

	var fullPrompt string

	// 2. Build dynamically based on whether history exists
	if context == "" {
		// First message of the day: Don't tell the AI to look for history
		system := `You are Aizen.
You are in a continuous conversation with the user (called Master).
Be concise, sharp, and actionable. No emojis.`

		fullPrompt = system +
			"\n\nMaster: " + userInput +
			"\nAizen: "
	} else {
		// Follow-up messages: Include history instructions
		system := `You are Aizen.
You are in a continuous conversation with the user (called Master).
You ARE given past conversation history below. You MUST use it to answer questions about the past.
NEVER say you lack memory.
Be concise, sharp, and actionable. No emojis.`

		fullPrompt = system +
			"\n\nConversation:\n" + context +
			"\n\nMaster: " + userInput +
			"\nAizen: "
	}

	// 3. Stream it
	res, err := c.askOllamaStream(fullPrompt)
	if err != nil {
		return "", err
	}

	// Safety check: strip accidental echoing of "Aizen:" from the model
	res = strings.TrimPrefix(res, "Aizen: ")
	res = strings.TrimPrefix(res, "Aizen:")
	res = strings.TrimSpace(res)

	// 4. Save it 
	AppendMemory(userInput, res)

	return res, nil
}

func (c *Client) AskCloud(prompt string) (string, error) {
	return c.callOpenRouter(prompt)
}