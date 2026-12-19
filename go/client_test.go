package iranrouter_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	iranrouter "github.com/IranRouter/examples/go"
)

func TestLoadConfigValidation(t *testing.T) {
	t.Run("rejects missing api key", func(t *testing.T) {
		t.Setenv("IRANROUTER_API_KEY", "")
		_, err := iranrouter.LoadConfig()
		if err == nil {
			t.Fatal("expected error when IRANROUTER_API_KEY is empty")
		}
		if !errors.Is(err, iranrouter.ErrMissingAPIKey) {
			t.Fatalf("expected ErrMissingAPIKey, got %v", err)
		}
	})

	t.Run("rejects whitespace-only api key", func(t *testing.T) {
		t.Setenv("IRANROUTER_API_KEY", "   \t\n  ")
		_, err := iranrouter.LoadConfig()
		if !errors.Is(err, iranrouter.ErrMissingAPIKey) {
			t.Fatalf("expected ErrMissingAPIKey, got %v", err)
		}
	})

	t.Run("applies defaults and trims base url trailing slash", func(t *testing.T) {
		t.Setenv("IRANROUTER_API_KEY", "ir-test-key-0001")
		t.Setenv("IRANROUTER_BASE_URL", "https://iranrouter.com/v1///")
		t.Setenv("IRANROUTER_MODEL", "")

		cfg, err := iranrouter.LoadConfig()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.BaseURL != "https://iranrouter.com/v1" {
			t.Fatalf("unexpected base URL: %q", cfg.BaseURL)
		}
		if cfg.Model != iranrouter.DefaultModel {
			t.Fatalf("expected default model %q, got %q", iranrouter.DefaultModel, cfg.Model)
		}
		if cfg.Timeout != iranrouter.DefaultTimeout {
			t.Fatalf("expected default timeout %v, got %v", iranrouter.DefaultTimeout, cfg.Timeout)
		}
	})

	t.Run("rejects insecure non-loopback http base url", func(t *testing.T) {
		t.Setenv("IRANROUTER_API_KEY", "ir-test-key-0001")
		t.Setenv("IRANROUTER_BASE_URL", "http://example.com/v1")

		_, err := iranrouter.LoadConfig()
		if !errors.Is(err, iranrouter.ErrInsecureBaseURL) {
			t.Fatalf("expected ErrInsecureBaseURL, got %v", err)
		}
	})

	t.Run("rejects base url with embedded credentials", func(t *testing.T) {
		t.Setenv("IRANROUTER_API_KEY", "ir-test-key-0001")
		t.Setenv("IRANROUTER_BASE_URL", "https://user:pass@iranrouter.com/v1")

		_, err := iranrouter.LoadConfig()
		if err == nil {
			t.Fatal("expected error for URL with userinfo")
		}
	})

	t.Run("allows loopback http base url for local testing", func(t *testing.T) {
		for _, u := range []string{
			"http://127.0.0.1:8080/v1",
			"http://localhost:8080/v1",
			"http://[::1]:8080/v1",
		} {
			t.Setenv("IRANROUTER_API_KEY", "ir-test-key-0001")
			t.Setenv("IRANROUTER_BASE_URL", u)

			if _, err := iranrouter.LoadConfig(); err != nil {
				t.Fatalf("expected loopback URL %q to be allowed, got %v", u, err)
			}
		}
	})

	t.Run("rejects non-http schemes", func(t *testing.T) {
		t.Setenv("IRANROUTER_API_KEY", "ir-test-key-0001")
		t.Setenv("IRANROUTER_BASE_URL", "file:///etc/passwd")

		if _, err := iranrouter.LoadConfig(); err == nil {
			t.Fatal("expected error for file:// scheme")
		}
	})
}

func TestConfigStringRedactsAPIKey(t *testing.T) {
	secret := "ir-super-secret-value-123456"
	cfg := iranrouter.Config{
		APIKey:  secret,
		BaseURL: iranrouter.DefaultBaseURL,
		Model:   iranrouter.DefaultModel,
	}
	if strings.Contains(cfg.String(), secret) {
		t.Fatal("Config.String() leaked API key")
	}
	if strings.Contains(cfg.GoString(), secret) {
		t.Fatal("Config.GoString() leaked API key")
	}
}

func TestChatCompletion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer ir-unit-key" {
			t.Errorf("unexpected auth header: %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("unexpected content type: %q", got)
		}

		var req iranrouter.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if req.Model != iranrouter.DefaultModel {
			t.Errorf("unexpected model: %q", req.Model)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(iranrouter.ChatResponse{
			ID:    "chatcmpl-1",
			Model: req.Model,
			Choices: []iranrouter.ChatChoice{
				{
					Index: 0,
					Message: iranrouter.Message{
						Role:    "assistant",
						Content: "Hello from mock IranRouter!",
					},
					FinishReason: "stop",
				},
			},
			Usage: &iranrouter.Usage{
				PromptTokens:     10,
				CompletionTokens: 6,
				TotalTokens:      16,
			},
		})
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resp, err := client.ChatCompletion(context.Background(), iranrouter.ChatRequest{
		Model: iranrouter.DefaultModel,
		Messages: []iranrouter.Message{
			{Role: "user", Content: "Hi"},
		},
	})
	if err != nil {
		t.Fatalf("ChatCompletion: %v", err)
	}
	if len(resp.Choices) != 1 || resp.Choices[0].Message.Content != "Hello from mock IranRouter!" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Usage == nil || resp.Usage.TotalTokens != 16 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
}

func TestChatCompletionAPIErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"message":"Use model without :free on pay-as-you-go keys","code":"model_plan_only"}}`))
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.ChatCompletion(context.Background(), iranrouter.ChatRequest{
		Model:    iranrouter.DefaultModel,
		Messages: []iranrouter.Message{{Role: "user", Content: "Hi"}},
	})
	if err == nil {
		t.Fatal("expected API error")
	}

	var apiErr *iranrouter.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden || apiErr.Code != "model_plan_only" {
		t.Fatalf("unexpected apiErr: %+v", apiErr)
	}
	if strings.Contains(apiErr.Error(), "ir-unit-key") {
		t.Fatal("API error leaked API key")
	}
}

func TestListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"z/model"},{"id":"a/model"}]}`))
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ids, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if len(ids) != 2 || ids[0] != "a/model" || ids[1] != "z/model" {
		t.Fatalf("expected sorted models [a/model z/model], got %v", ids)
	}
}

func TestStreamChatCompletion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req iranrouter.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if !req.Stream {
			t.Errorf("expected stream=true")
		}
		if req.StreamOptions == nil || !req.StreamOptions.IncludeUsage {
			t.Errorf("expected stream_options.include_usage=true")
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("response writer does not implement http.Flusher")
			return
		}

		events := []string{
			": keep-alive\n\n",
			"data: {\"choices\":[{\"delta\":{\"content\":\"Hello \"}}]}\n\n",
			"data: {\"choices\":[{\"delta\":{\"content\":\"world\"}}]}\n\n",
			"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":4,\"completion_tokens\":2,\"total_tokens\":6}}\n\n",
			"data: [DONE]\n\n",
		}
		for _, ev := range events {
			_, _ = io.WriteString(w, ev)
			flusher.Flush()
		}
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	var out strings.Builder
	usage, err := client.StreamChatCompletion(
		context.Background(),
		iranrouter.ChatRequest{
			Model:    iranrouter.DefaultModel,
			Messages: []iranrouter.Message{{Role: "user", Content: "Hi"}},
		},
		func(delta string) error {
			out.WriteString(delta)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("StreamChatCompletion: %v", err)
	}
	if out.String() != "Hello world" {
		t.Fatalf("expected 'Hello world', got %q", out.String())
	}
	if usage == nil || usage.TotalTokens != 6 {
		t.Fatalf("expected usage total_tokens=6, got %+v", usage)
	}
}

func TestStreamChatCompletionInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {not-valid-json}\n\n")
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.StreamChatCompletion(
		context.Background(),
		iranrouter.ChatRequest{
			Model:    iranrouter.DefaultModel,
			Messages: []iranrouter.Message{{Role: "user", Content: "Hi"}},
		},
		func(string) error { return nil },
	)
	if err == nil || !strings.Contains(err.Error(), "decode SSE chunk") {
		t.Fatalf("expected SSE JSON decode error, got %v", err)
	}
}

func TestRunToolLoop(t *testing.T) {
	var mu sync.Mutex
	step := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		current := step
		step++
		mu.Unlock()

		var req iranrouter.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		if current == 0 {
			_ = json.NewEncoder(w).Encode(iranrouter.ChatResponse{
				Choices: []iranrouter.ChatChoice{
					{
						FinishReason: "tool_calls",
						Message: iranrouter.Message{
							Role: "assistant",
							ToolCalls: []iranrouter.ToolCall{
								{
									ID:   "call_1",
									Type: "function",
									Function: iranrouter.FunctionCall{
										Name:      "get_weather",
										Arguments: `{"city":"Tehran"}`,
									},
								},
							},
						},
					},
				},
			})
			return
		}

		last := req.Messages[len(req.Messages)-1]
		if last.Role != "tool" || last.ToolCallID != "call_1" {
			t.Errorf("expected tool reply message, got %+v", last)
		}
		_ = json.NewEncoder(w).Encode(iranrouter.ChatResponse{
			Choices: []iranrouter.ChatChoice{
				{
					FinishReason: "stop",
					Message: iranrouter.Message{
						Role:    "assistant",
						Content: "Weather in Tehran is sunny.",
					},
				},
			},
		})
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	tools := []iranrouter.Tool{
		{
			Type: "function",
			Function: iranrouter.FunctionDef{
				Name:        "get_weather",
				Description: "Get weather for a city",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"city": map[string]any{"type": "string"},
					},
					"required": []string{"city"},
				},
			},
		},
	}

	reply, err := client.RunToolLoop(
		context.Background(),
		iranrouter.DefaultModel,
		[]iranrouter.Message{{Role: "user", Content: "What is the weather in Tehran?"}},
		tools,
		map[string]iranrouter.ToolHandler{
			"get_weather": func(ctx context.Context, args json.RawMessage) (string, error) {
				return `{"city":"Tehran","temp_c":22,"condition":"sunny"}`, nil
			},
		},
		4,
	)
	if err != nil {
		t.Fatalf("RunToolLoop: %v", err)
	}
	if reply != "Weather in Tehran is sunny." {
		t.Fatalf("unexpected reply: %q", reply)
	}
}

func TestRunToolLoopRejectsUnknownToolAndMaxTurns(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(iranrouter.ChatResponse{
			Choices: []iranrouter.ChatChoice{
				{
					FinishReason: "tool_calls",
					Message: iranrouter.Message{
						Role: "assistant",
						ToolCalls: []iranrouter.ToolCall{
							{
								ID:   "call_loop",
								Type: "function",
								Function: iranrouter.FunctionCall{
									Name:      "unknown_tool",
									Arguments: `{}`,
								},
							},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.RunToolLoop(
		context.Background(),
		iranrouter.DefaultModel,
		[]iranrouter.Message{{Role: "user", Content: "Loop"}},
		nil,
		map[string]iranrouter.ToolHandler{},
		2,
	)
	if err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("expected unknown tool error, got %v", err)
	}

	// Infinite loop with a known tool should stop cleanly at maxTurns.
	_, err = client.RunToolLoop(
		context.Background(),
		iranrouter.DefaultModel,
		[]iranrouter.Message{{Role: "user", Content: "Loop"}},
		nil,
		map[string]iranrouter.ToolHandler{
			"unknown_tool": func(context.Context, json.RawMessage) (string, error) {
				return `{"ok":true}`, nil
			},
		},
		2,
	)
	if !errors.Is(err, iranrouter.ErrMaxToolTurnsExceeded) {
		t.Fatalf("expected ErrMaxToolTurnsExceeded, got %v", err)
	}
}

func TestConcurrentRequestsRaceSafety(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"m1"}]}`))
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.ListModels(context.Background()); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent ListModels failed: %v", err)
	}
}

func TestClientRejectsOversizedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[{"id":"`)
		_, _ = io.WriteString(w, strings.Repeat("a", int(iranrouter.MaxResponseBytes)+1024))
		_, _ = io.WriteString(w, `"}]}`)
	}))
	defer srv.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: srv.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	if _, err := client.ListModels(context.Background()); !errors.Is(err, iranrouter.ErrResponseTooLarge) {
		t.Fatalf("expected ErrResponseTooLarge, got %v", err)
	}
}

func TestClientStripsAuthOnCrossOriginRedirect(t *testing.T) {
	var targetAuth string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"redirected"}]}`))
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/v1/models", http.StatusFound)
	}))
	defer redirector.Close()

	client, err := iranrouter.NewClient(iranrouter.Config{
		APIKey:  "ir-unit-key",
		BaseURL: redirector.URL + "/v1",
		Model:   iranrouter.DefaultModel,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	if _, err := client.ListModels(context.Background()); err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if targetAuth != "" {
		t.Fatalf("expected Authorization header to be stripped on cross-origin redirect, got %q", targetAuth)
	}
}

func TestNormalizeBaseURLRejectsDowngradeSchemes(t *testing.T) {
	for _, raw := range []string{
		"http://iranrouter.com/v1",
		"ftp://iranrouter.com/v1",
	} {
		if _, err := iranrouter.NormalizeBaseURL(raw); !errors.Is(err, iranrouter.ErrInsecureBaseURL) {
			t.Fatalf("expected ErrInsecureBaseURL for %q, got %v", raw, err)
		}
	}
	if _, err := iranrouter.NormalizeBaseURL("javascript:alert(1)"); err == nil {
		t.Fatal("expected error for javascript: scheme")
	}
}
