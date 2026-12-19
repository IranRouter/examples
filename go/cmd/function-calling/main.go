package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	iranrouter "github.com/IranRouter/examples/go"
)

type weatherArgs struct {
	City string `json:"city"`
}

func main() {
	cfg, err := iranrouter.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	client, err := iranrouter.NewClient(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	tools := []iranrouter.Tool{
		{
			Type: "function",
			Function: iranrouter.FunctionDef{
				Name:        "get_weather",
				Description: "Get sample current weather for a city (demo data).",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"city": map[string]any{"type": "string", "description": "City name"},
					},
					"required": []string{"city"},
				},
			},
		},
	}

	handlers := map[string]iranrouter.ToolHandler{
		"get_weather": func(_ context.Context, raw json.RawMessage) (string, error) {
			var args weatherArgs
			if err := json.Unmarshal(raw, &args); err != nil {
				return "", err
			}
			// Demo stub — replace with a real weather API in production.
			res, err := json.Marshal(map[string]any{
				"city":      args.City,
				"temp_c":    22,
				"condition": "sunny",
				"demo":      true,
			})
			return string(res), err
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	answer, err := client.RunToolLoop(
		ctx,
		cfg.Model,
		[]iranrouter.Message{{Role: "user", Content: "What is the weather in Tehran right now?"}},
		tools,
		handlers,
		4,
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(answer)
}
