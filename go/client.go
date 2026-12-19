// Package iranrouter provides a minimal, zero-dependency OpenAI-compatible client
// for the IranRouter API examples.
package iranrouter

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the OpenAI-compatible IranRouter API endpoint.
	DefaultBaseURL = "https://iranrouter.com/v1"
	// DefaultModel is included in the IranRouter free plan.
	// On a pay-as-you-go key, omit the ":free" suffix.
	DefaultModel = "deepseek/deepseek-v4-flash:free"
	// DefaultTimeout bounds non-streaming HTTP requests.
	DefaultTimeout = 30 * time.Second
	// MaxResponseBytes caps non-streaming response bodies to prevent excessive memory use.
	MaxResponseBytes int64 = 10 << 20 // 10 MiB
	maxSSELineBytes        = 1 << 20  // 1 MiB
)

var (
	// ErrMissingAPIKey indicates IRANROUTER_API_KEY was not provided.
	ErrMissingAPIKey = errors.New("IRANROUTER_API_KEY is required")
	// ErrInsecureBaseURL indicates a non-HTTPS, non-loopback base URL was supplied.
	ErrInsecureBaseURL = errors.New("base URL must use HTTPS (HTTP is only allowed for loopback hosts)")
	// ErrResponseTooLarge indicates an HTTP response exceeded MaxResponseBytes.
	ErrResponseTooLarge = errors.New("API response exceeded maximum allowed size")
	// ErrMaxToolTurnsExceeded indicates a tool-calling loop did not finish within maxTurns.
	ErrMaxToolTurnsExceeded = errors.New("maximum tool-calling turns exceeded")
)

// Config holds client settings for IranRouter.
type Config struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

// String redacts the API key when formatted.
func (c Config) String() string {
	return fmt.Sprintf("Config{APIKey:[REDACTED], BaseURL:%q, Model:%q, Timeout:%s}", c.BaseURL, c.Model, c.Timeout)
}

// GoString redacts the API key when formatted with %#v.
func (c Config) GoString() string {
	return c.String()
}

// LoadConfig reads IranRouter settings from environment variables.
func LoadConfig() (Config, error) {
	apiKey := strings.TrimSpace(os.Getenv("IRANROUTER_API_KEY"))
	if apiKey == "" {
		return Config{}, ErrMissingAPIKey
	}

	rawBaseURL := strings.TrimSpace(os.Getenv("IRANROUTER_BASE_URL"))
	if rawBaseURL == "" {
		rawBaseURL = DefaultBaseURL
	}
	baseURL, err := NormalizeBaseURL(rawBaseURL)
	if err != nil {
		return Config{}, err
	}

	model := strings.TrimSpace(os.Getenv("IRANROUTER_MODEL"))
	if model == "" {
		model = DefaultModel
	}

	return Config{
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   model,
		Timeout: DefaultTimeout,
	}, nil
}

// NormalizeBaseURL validates and normalizes an IranRouter API base URL.
func NormalizeBaseURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid base URL: missing host")
	}
	if u.User != nil {
		return "", fmt.Errorf("invalid base URL: embedded credentials are not allowed")
	}

	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "https":
		// Allowed for all hosts.
	case "http":
		if !isLoopbackHost(u.Hostname()) {
			return "", ErrInsecureBaseURL
		}
	default:
		return "", ErrInsecureBaseURL
	}

	u.Scheme = scheme
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// APIError describes a non-2xx JSON or plain-text response from the API.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("iranrouter API error (status %d, code %s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("iranrouter API error (status %d): %s", e.StatusCode, e.Message)
}

type apiErrorEnvelope struct {
	Error struct {
		Message string `json:"message"`
		Code    string `json:"code"`
	} `json:"error"`
}

// Message represents a chat message.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// Tool describes an available function tool.
type Tool struct {
	Type     string      `json:"type"`
	Function FunctionDef `json:"function"`
}

// FunctionDef defines a tool's name, description, and JSON Schema parameters.
type FunctionDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

// ToolCall represents a tool invocation requested by the model.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall carries the target function name and JSON-encoded arguments.
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// StreamOptions configures SSE streaming extras such as usage reporting.
type StreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

// ChatRequest is the payload sent to POST /chat/completions.
type ChatRequest struct {
	Model         string         `json:"model"`
	Messages      []Message      `json:"messages"`
	Tools         []Tool         `json:"tools,omitempty"`
	Stream        bool           `json:"stream,omitempty"`
	StreamOptions *StreamOptions `json:"stream_options,omitempty"`
	MaxTokens     int            `json:"max_tokens,omitempty"`
}

// Usage reports token usage for a request.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatChoice is a single completion candidate.
type ChatChoice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// ChatResponse is returned by POST /chat/completions.
type ChatResponse struct {
	ID      string       `json:"id"`
	Model   string       `json:"model"`
	Choices []ChatChoice `json:"choices"`
	Usage   *Usage       `json:"usage,omitempty"`
}

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Usage *Usage `json:"usage,omitempty"`
}

type modelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

// ToolHandler executes a local tool requested by the model.
type ToolHandler func(ctx context.Context, args json.RawMessage) (string, error)

// Client is a concurrency-safe HTTP client for IranRouter.
type Client struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	httpClient *http.Client
}

// NewClient constructs a validated Client. It is safe for concurrent use.
func NewClient(cfg Config) (*Client, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	baseURL, err := NormalizeBaseURL(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
		IdleConnTimeout:       90 * time.Second,
	}

	httpClient := &http.Client{
		// Avoid setting Client.Timeout so long-lived SSE streams obey the caller's context.
		// Non-streaming methods apply c.timeout via context.WithTimeout.
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("stopped after 5 redirects")
			}
			prev := via[len(via)-1]
			if strings.EqualFold(prev.URL.Scheme, "https") && !strings.EqualFold(req.URL.Scheme, "https") {
				return ErrInsecureBaseURL
			}
			if !strings.EqualFold(prev.URL.Host, req.URL.Host) {
				req.Header.Del("Authorization")
			}
			return nil
		},
	}

	return &Client{
		apiKey:     apiKey,
		baseURL:    baseURL,
		timeout:    timeout,
		httpClient: httpClient,
	}, nil
}

func (c *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		reader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrResponseTooLarge
	}
	return data, nil
}

func parseAPIError(statusCode int, body []byte) error {
	var env apiErrorEnvelope
	if err := json.Unmarshal(body, &env); err == nil && (env.Error.Message != "" || env.Error.Code != "") {
		return &APIError{
			StatusCode: statusCode,
			Code:       env.Error.Code,
			Message:    env.Error.Message,
		}
	}
	msg := strings.TrimSpace(string(body))
	if len(msg) > 256 {
		msg = msg[:256] + "..."
	}
	return &APIError{
		StatusCode: statusCode,
		Message:    msg,
	}
}

// ChatCompletion sends a non-streaming chat completion request.
func (c *Client) ChatCompletion(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	req.Stream = false
	req.StreamOptions = nil

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	httpReq, err := c.newRequest(ctx, http.MethodPost, "/chat/completions", req)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send chat completion request: %w", err)
	}
	defer resp.Body.Close()

	body, err := readBounded(resp.Body, MaxResponseBytes)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, body)
	}

	var out ChatResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decode chat completion response: %w", err)
	}
	return &out, nil
}

// ListModels returns sorted, unique model IDs accessible to the configured API key.
func (c *Client) ListModels(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	httpReq, err := c.newRequest(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send list models request: %w", err)
	}
	defer resp.Body.Close()

	body, err := readBounded(resp.Body, MaxResponseBytes)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, body)
	}

	var out modelsResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decode models response: %w", err)
	}

	seen := make(map[string]struct{}, len(out.Data))
	ids := make([]string, 0, len(out.Data))
	for _, m := range out.Data {
		if m.ID == "" {
			continue
		}
		if _, exists := seen[m.ID]; exists {
			continue
		}
		seen[m.ID] = struct{}{}
		ids = append(ids, m.ID)
	}
	slices.Sort(ids)
	return ids, nil
}

// StreamChatCompletion streams SSE delta content chunks and returns final usage when available.
func (c *Client) StreamChatCompletion(ctx context.Context, req ChatRequest, onDelta func(string) error) (*Usage, error) {
	req.Stream = true
	req.StreamOptions = &StreamOptions{IncludeUsage: true}

	httpReq, err := c.newRequest(ctx, http.MethodPost, "/chat/completions", req)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send streaming request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, readErr := readBounded(resp.Body, MaxResponseBytes)
		if readErr != nil {
			return nil, readErr
		}
		return nil, parseAPIError(resp.StatusCode, body)
	}

	reader := bufio.NewReaderSize(resp.Body, 64<<10)
	var usage *Usage
	for {
		if err := ctx.Err(); err != nil {
			return usage, err
		}
		line, err := readSSELine(reader, maxSSELineBytes)
		if err != nil && !errors.Is(err, io.EOF) {
			return usage, fmt.Errorf("read SSE stream: %w", err)
		}

		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "data:") {
			payload := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
			if payload == "[DONE]" {
				return usage, nil
			}
			var chunk streamChunk
			if jsonErr := json.Unmarshal([]byte(payload), &chunk); jsonErr != nil {
				return usage, fmt.Errorf("decode SSE chunk: %w", jsonErr)
			}
			if chunk.Usage != nil {
				usage = chunk.Usage
			}
			for _, choice := range chunk.Choices {
				if choice.Delta.Content != "" && onDelta != nil {
					if cbErr := onDelta(choice.Delta.Content); cbErr != nil {
						return usage, cbErr
					}
				}
			}
		}

		if errors.Is(err, io.EOF) {
			return usage, nil
		}
	}
}

func readSSELine(r *bufio.Reader, maxLen int) (string, error) {
	var buf bytes.Buffer
	for {
		fragment, isPrefix, err := r.ReadLine()
		if buf.Len()+len(fragment) > maxLen {
			return "", errors.New("SSE line exceeded maximum allowed size")
		}
		buf.Write(fragment)
		if err != nil {
			return buf.String(), err
		}
		if !isPrefix {
			return buf.String(), nil
		}
	}
}

// RunToolLoop runs a bounded OpenAI-compatible function-calling loop.
func (c *Client) RunToolLoop(
	ctx context.Context,
	model string,
	initialMessages []Message,
	tools []Tool,
	handlers map[string]ToolHandler,
	maxTurns int,
) (string, error) {
	if maxTurns <= 0 {
		return "", fmt.Errorf("maxTurns must be positive")
	}

	messages := slices.Clone(initialMessages)
	for range maxTurns {
		resp, err := c.ChatCompletion(ctx, ChatRequest{
			Model:    model,
			Messages: messages,
			Tools:    tools,
		})
		if err != nil {
			return "", err
		}
		if len(resp.Choices) == 0 {
			return "", nil
		}

		assistantMsg := resp.Choices[0].Message
		if len(assistantMsg.ToolCalls) == 0 {
			return assistantMsg.Content, nil
		}

		messages = append(messages, assistantMsg)
		for _, tc := range assistantMsg.ToolCalls {
			handler, ok := handlers[tc.Function.Name]
			if !ok || handler == nil {
				return "", fmt.Errorf("unknown tool requested: %q", tc.Function.Name)
			}
			args := json.RawMessage(tc.Function.Arguments)
			if !json.Valid(args) {
				return "", fmt.Errorf("invalid JSON arguments for tool %q", tc.Function.Name)
			}
			result, err := handler(ctx, args)
			if err != nil {
				return "", fmt.Errorf("tool %q failed: %w", tc.Function.Name, err)
			}
			messages = append(messages, Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Content:    result,
			})
		}
	}

	return "", ErrMaxToolTurnsExceeded
}
