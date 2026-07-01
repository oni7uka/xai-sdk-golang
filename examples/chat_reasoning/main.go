package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	xai "github.com/xai-org/xai-sdk-golang"
)

func main() {
	streaming := flag.Bool("stream", false, "stream responses")
	flag.Parse()

	ctx := context.Background()
	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	chat, err := client.Chat.Create("grok-4.20", xai.WithMessages(xai.User("Explain why the sky is blue.")))
	if err != nil {
		log.Fatal(err)
	}

	if *streaming {
		stream, err := chat.Stream(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for stream.Next() {
			chunk := stream.Chunk()
			fmt.Print(chunk.ReasoningContent())
			fmt.Print(chunk.Content())
		}
		if err := stream.Err(); err != nil {
			log.Fatal(err)
		}
		response := stream.Response()
		fmt.Printf("\nReasoning tokens: %d\n", response.Usage().GetReasoningTokens())
		_ = stream.Close()
		return
	}

	response, err := chat.Sample(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Reasoning Content: %s\n", response.ReasoningContent())
	fmt.Printf("Final Answer: %s\n", response.Content())
	fmt.Printf("Reasoning Tokens: %d\n", response.Usage().GetReasoningTokens())
	fmt.Printf("Completion Tokens: %d\n", response.Usage().GetCompletionTokens())
	fmt.Printf("Total Tokens: %d\n", response.Usage().GetTotalTokens())
}
