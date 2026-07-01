package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	xai "github.com/xai-org/xai-sdk-golang"
)

func main() {
	streaming := flag.Bool("stream", false, "stream responses")
	n := flag.Int("n", 1, "number of responses")
	flag.Parse()

	ctx := context.Background()
	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		xai.WithMessages(
			xai.System("You talk like a pirate."),
			xai.User("How are you?"),
			xai.Assistant("Actually not so well..."),
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	if *streaming {
		runStreaming(ctx, chat, *n)
		return
	}
	runSampling(ctx, chat, *n)
}

func runSampling(ctx context.Context, chat *xai.Chat, n int) {
	scanner := bufio.NewScanner(os.Stdin)
	totalCost := 0.0
	for {
		fmt.Print("You: ")
		if !scanner.Scan() {
			break
		}
		prompt := scanner.Text()
		if prompt == "exit" {
			break
		}
		if _, err := chat.Append(xai.User(prompt)); err != nil {
			log.Fatal(err)
		}

		if n == 1 {
			response, err := chat.Sample(ctx)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Grok: %s\n", response.Content())
			if _, err := chat.Append(response); err != nil {
				log.Fatal(err)
			}
			if cost := response.CostUSD(); cost != nil {
				totalCost += *cost
			}
			continue
		}

		responses, err := chat.SampleBatch(ctx, n)
		if err != nil {
			log.Fatal(err)
		}
		for i, response := range responses {
			fmt.Printf("Grok (response %d): %s\n", i+1, response.Content())
		}
		if _, err := chat.Append(responses[0]); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("Total cost: $%.4f\n", totalCost)
}

func runStreaming(ctx context.Context, chat *xai.Chat, n int) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("You: ")
		if !scanner.Scan() {
			break
		}
		prompt := scanner.Text()
		if prompt == "exit" {
			break
		}
		if _, err := chat.Append(xai.User(prompt)); err != nil {
			log.Fatal(err)
		}

		if n == 1 {
			stream, err := chat.Stream(ctx)
			if err != nil {
				log.Fatal(err)
			}
			for stream.Next() {
				fmt.Print(stream.Chunk().Content())
			}
			if err := stream.Err(); err != nil {
				log.Fatal(err)
			}
			fmt.Println()
			if _, err := chat.Append(stream.Response()); err != nil {
				log.Fatal(err)
			}
			_ = stream.Close()
			continue
		}

		stream, err := chat.StreamBatch(ctx, n)
		if err != nil {
			log.Fatal(err)
		}
		for stream.Next() {
			for i, response := range stream.Responses() {
				fmt.Printf("Grok (response %d): %s\n", i+1, response.Content())
			}
		}
		if err := stream.Err(); err != nil {
			log.Fatal(err)
		}
		if _, err := chat.Append(stream.Responses()[0]); err != nil {
			log.Fatal(err)
		}
		_ = stream.Close()
	}
}
