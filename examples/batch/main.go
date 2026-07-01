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

	batch, err := client.Batch.Create(ctx, "capital-and-media-batch")
	if err != nil {
		log.Fatal(err)
	}

	chat, err := client.Chat.Create(
		"grok-4",
		xai.WithBatchRequestID("capital_uk"),
		xai.WithMaxTokens(200),
	)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := chat.Append(xai.User("What is the capital of the UK?")); err != nil {
		log.Fatal(err)
	}

	imageRequest, err := client.Image.Prepare(
		"A cinematic skyline at sunset",
		"grok-imagine-image",
		xai.WithImageBatchRequestID("skyline_image"),
		xai.WithImageAspectRatio(xai.ImageAspectRatio16x9),
	)
	if err != nil {
		log.Fatal(err)
	}

	videoRequest, err := client.Video.Prepare(
		"A slow aerial shot over the same skyline",
		"grok-imagine-video",
		xai.WithVideoBatchRequestID("skyline_video"),
		xai.WithVideoDuration(6),
	)
	if err != nil {
		log.Fatal(err)
	}

	if err := client.Batch.Add(ctx, batch.GetBatchId(), chat, imageRequest, videoRequest); err != nil {
		log.Fatal(err)
	}

	results, err := client.Batch.ListResults(ctx, batch.GetBatchId(), xai.WithBatchLimit(100))
	if err != nil {
		log.Fatal(err)
	}

	for _, result := range results.Results() {
		if result.HasError() {
			fmt.Printf("%s failed: %s\n", result.BatchRequestID(), deref(result.ErrorMessage()))
			continue
		}
		switch {
		case result.Response().Content() != "":
			fmt.Printf("%s chat: %s\n", result.BatchRequestID(), result.Response().Content())
		case result.ImageResponse().Model() != "":
			fmt.Printf("%s image model: %s\n", result.BatchRequestID(), result.ImageResponse().Model())
		case result.VideoResponse().Model() != "":
			fmt.Printf("%s video model: %s\n", result.BatchRequestID(), result.VideoResponse().Model())
		default:
			fmt.Printf("%s succeeded\n", result.BatchRequestID())
		}
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
