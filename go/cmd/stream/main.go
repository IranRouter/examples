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

	usage, err := client.StreamChatCompletion(
		ctx,
		iranrouter.ChatRequest{
			Model: cfg.Model,
			Messages: []iranrouter.Message{
				{Role: "user", Content: "Write a short story in two sentences."},
			},
		},
		func(delta string) error {
			_, writeErr := fmt.Print(delta)
			return writeErr
		},
	)
	fmt.Println()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if usage != nil {
		fmt.Fprintf(os.Stderr, "tokens: prompt=%d completion=%d total=%d\n",
			usage.PromptTokens, usage.CompletionTokens, usage.TotalTokens)
	}
}
