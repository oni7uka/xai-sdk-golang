package main

import (
	"context"
	"fmt"
	"log"

	xai "github.com/xai-org/xai-sdk-golang"
)

func main() {
	ctx := context.Background()
	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		xai.WithStoreMessages(true),
		xai.WithMessages(
			xai.System("You give brief answers."),
			xai.User("Tell me about xAI."),
		),
	)
	if err != nil {
		log.Fatal(err)
	}
	original, err := chat.Sample(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Original response: %s\n", original.Content())

	followUp, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		xai.WithStoreMessages(true),
		xai.WithPreviousResponseID(original.ID()),
		xai.WithMessages(xai.User("Who was the founder?")),
	)
	if err != nil {
		log.Fatal(err)
	}
	response, err := followUp.Sample(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Follow-up response: %s\n", response.Content())

	retrieved, err := client.Chat.GetStoredCompletion(ctx, original.ID())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Retrieved responses: %d\n", len(retrieved))
}
