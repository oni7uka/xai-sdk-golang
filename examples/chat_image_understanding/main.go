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

	chat, err := client.Chat.Create("grok-4.20-non-reasoning")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := chat.Append(xai.User(
		"What do these images have in common?",
		xai.Image("https://www.nasa.gov/wp-content/uploads/2025/04/51d-9092large.jpg", xai.WithImageDetail(xai.ImageDetailHigh)),
		xai.Image("https://www.nasa.gov/wp-content/uploads/2025/04/0101247orig-1.jpg", xai.WithImageDetail(xai.ImageDetailHigh)),
	)); err != nil {
		log.Fatal(err)
	}

	response, err := chat.Sample(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(response.Content())
	fmt.Printf("image prompt tokens: %d\n", response.Usage().GetPromptImageTokens())
}
