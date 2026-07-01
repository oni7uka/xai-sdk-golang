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
		"grok-4.3",
		xai.WithUseEncryptedContent(true),
		xai.WithMessages(
			xai.System("You are a concise and knowledgeable science tutor."),
			xai.User("What is the Higgs boson and why is it important?"),
			xai.Assistant("The Higgs boson is tied to the field that gives mass to fundamental particles."),
			xai.User("How does the Higgs mechanism actually work?"),
			xai.Assistant("Particles interact with the Higgs field; stronger interactions correspond to more mass."),
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	compaction, err := chat.Compact(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Compaction ID: %s\n", compaction.ID())
	fmt.Printf("Dropped messages: %d\n", compaction.DroppedMessageCount())

	if _, err := chat.Append(xai.User("Based on our earlier conversation, what gives particles their mass?")); err != nil {
		log.Fatal(err)
	}
	response, err := chat.Sample(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(response.Content())
}
