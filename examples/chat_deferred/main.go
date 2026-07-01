package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	xai "github.com/xai-org/xai-sdk-golang"
)

func main() {
	n := flag.Int("n", 1, "number of responses")
	timeout := flag.Duration("timeout", 5*time.Minute, "polling timeout")
	interval := flag.Duration("interval", 100*time.Millisecond, "polling interval")
	flag.Parse()

	ctx := context.Background()
	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20-non-reasoning", xai.WithMessages(xai.User("Hello")))
	if err != nil {
		log.Fatal(err)
	}

	if *n > 1 {
		responses, err := chat.DeferBatch(ctx, *n, xai.WithPollTimeout(*timeout), xai.WithPollInterval(*interval))
		if err != nil {
			log.Fatal(err)
		}
		for _, response := range responses {
			fmt.Println(response.Content())
		}
		return
	}

	response, err := chat.Defer(ctx, xai.WithPollTimeout(*timeout), xai.WithPollInterval(*interval))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(response.Content())
}
