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

	fileContent, err := xai.File(
		xai.FileData([]byte("quarter,revenue\nQ1,120\nQ2,180\n")),
		xai.WithFilename("revenue.csv"),
		xai.WithMIMEType("text/csv"),
	)
	if err != nil {
		log.Fatal(err)
	}
	chat, err := client.Chat.Create(
		"grok-4.20",
		xai.WithMessages(xai.User("What changed between quarters?", fileContent)),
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
