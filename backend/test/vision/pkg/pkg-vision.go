package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/prasanga/ai-gateway/pkg/vision"
)

func main() {
	apiKey := os.Getenv("QWEN_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "ERROR: QWEN_API_KEY not set")
		os.Exit(1)
	}

	model := "qwen-vl-max"
	if m := os.Getenv("MODEL"); m != "" {
		model = m
	}

	baseURL := "https://api.mulerouter.ai/vendors/openai/v1"

	imgData, err := os.ReadFile("../1.png")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: read image: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Image size: %d bytes\n", len(imgData))

	client := vision.New(baseURL, apiKey, model)

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	resp, err := client.Analyze(ctx, imgData, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}

	_ = resp
}
