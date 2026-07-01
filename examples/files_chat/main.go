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

	uploaded, err := client.Files.Upload(ctx, xai.FilePath("report.pdf"))
	if err != nil {
		log.Fatal(err)
	}

	fileContent, err := xai.File(xai.FileID(uploaded.GetId()))
	if err != nil {
		log.Fatal(err)
	}
	chat, err := client.Chat.Create(
		"grok-4.20",
		xai.WithMessages(xai.User("Summarize this report.", fileContent)),
	)
	if err != nil {
		log.Fatal(err)
	}

	response, err := chat.Sample(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(response.Content())
}
