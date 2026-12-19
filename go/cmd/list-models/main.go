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

	models, err := client.ListModels(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, id := range models {
		fmt.Println(id)
	}
}
