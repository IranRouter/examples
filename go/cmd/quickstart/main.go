package main

import (
	"context"
	"fmt"
	"os"

	iranrouter "github.com/IranRouter/examples/go"
)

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

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	resp, err := client.ChatCompletion(ctx, iranrouter.ChatRequest{
		Model: cfg.Model,
		Messages: []iranrouter.Message{
			{Role: "user", Content: "Hello! Introduce yourself."},
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
	}
}
