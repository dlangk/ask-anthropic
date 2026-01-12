package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

const (
	apiURL     = "https://api.anthropic.com/v1/messages"
	apiVersion = "2023-06-01"
	model      = "claude-3-5-haiku-20241022"
)

// Request types
type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Stream    bool      `json:"stream"`
	Messages  []message `json:"messages"`
}

// SSE response types
type delta struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type sseEvent struct {
	Type  string `json:"type"`
	Delta delta  `json:"delta"`
}

func main() {
	// 1. Parse args
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: ask-anthropic \"your question\"")
		os.Exit(1)
	}
	question := strings.Join(os.Args[1:], " ")
	if question == "" {
		fmt.Fprintln(os.Stderr, "Error: question cannot be empty")
		os.Exit(1)
	}

	// 2. Get API key
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: ANTHROPIC_API_KEY environment variable not set")
		os.Exit(1)
	}

	// 3. Build request body
	reqBody := request{
		Model:     model,
		MaxTokens: 4096,
		Stream:    true,
		Messages: []message{
			{Role: "user", Content: question},
		},
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to marshal request: %v\n", err)
		os.Exit(1)
	}

	// 4. Create HTTP request with optimizations
	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create request: %v\n", err)
		os.Exit(1)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Anthropic-Version", apiVersion)
	req.Header.Set("Accept-Encoding", "identity") // Skip compression overhead

	// Force HTTP/1.1 to avoid HTTP/2 handshake overhead
	transport := &http.Transport{
		ForceAttemptHTTP2: false,
	}
	client := &http.Client{Transport: transport}

	// 5. Make request
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	// Check for HTTP errors
	if resp.StatusCode != http.StatusOK {
		var errBody bytes.Buffer
		errBody.ReadFrom(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: API returned %d: %s\n", resp.StatusCode, errBody.String())
		os.Exit(1)
	}

	// 6. Stream response with 16KB buffer
	reader := bufio.NewReaderSize(resp.Body, 16*1024)

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}

		// Skip empty lines and non-data lines
		lineStr := strings.TrimSpace(string(line))
		if !strings.HasPrefix(lineStr, "data: ") {
			continue
		}

		// Extract JSON data
		data := strings.TrimPrefix(lineStr, "data: ")
		if data == "[DONE]" {
			break
		}

		// Parse SSE event
		var event sseEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		// Extract and print text delta immediately
		if event.Type == "content_block_delta" && event.Delta.Type == "text_delta" {
			os.Stdout.WriteString(event.Delta.Text)
		}
	}

	// Print final newline
	os.Stdout.WriteString("\n")
}
