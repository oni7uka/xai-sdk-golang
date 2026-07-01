package main

import (
	"context"
	"fmt"
	"log"
	"time"

	xai "github.com/xai-org/xai-sdk-golang"
)

func main() {
	ctx := context.Background()

	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	chat, err := client.Chat.Create(
		"grok-4.20",
		xai.WithMessages(xai.User("Summarize recent xAI news and show any code you use.")),
		xai.WithTools(
			xai.WebSearch(
				xai.WithAllowedDomains("x.ai"),
				xai.WithEnableImageSearch(true),
				xai.WithUserLocation("US", "San Francisco", "CA", "America/Los_Angeles"),
			),
			xai.XSearchTool(
				xai.WithXSearchFromDate(from),
				xai.WithAllowedXHandles("xai"),
				xai.WithEnableXImageUnderstanding(true),
			),
			xai.CodeExecution(),
			xai.CollectionsSearch(
				[]string{"collection-id"},
				xai.WithCollectionsSearchLimit(5),
				xai.WithCollectionsSearchRetrievalMode(xai.RetrievalModeHybrid),
			),
		),
		xai.WithInclude(
			xai.IncludeVerboseStreaming,
			xai.IncludeCodeExecutionCallOutput,
			xai.IncludeCollectionsSearchCallOutput,
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	stream, err := chat.Stream(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	for stream.Next() {
		chunk := stream.Chunk()
		for _, toolCall := range chunk.ToolCalls() {
			fmt.Printf("tool call type: %s\n", xai.GetToolCallType(toolCall))
		}
		fmt.Print(chunk.Content())
	}
	if err := stream.Err(); err != nil {
		log.Fatal(err)
	}

	response := stream.Response()
	fmt.Printf("\n\ncitations: %v\n", response.Citations())
	fmt.Printf("server-side tool usage: %v\n", response.ServerSideToolUsage())
	if cost := response.CostUSD(); cost != nil {
		fmt.Printf("cost: $%.4f\n", *cost)
	}
}
