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

	response, err := client.Image.Sample(
		ctx,
		"A cinematic sunset over a glass city",
		"grok-imagine-image",
		xai.WithImageAspectRatio(xai.ImageAspectRatio16x9),
		xai.WithImageResolution(xai.ImageResolution2K),
		xai.WithImageFormat(xai.ImageFormatURL),
	)
	if err != nil {
		log.Fatal(err)
	}

	url, err := response.URL()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("generated image: %s\n", url)
	if cost := response.CostUSD(); cost != nil {
		fmt.Printf("cost: $%.4f\n", *cost)
	}

	edited, err := client.Image.Sample(
		ctx,
		"Blend <IMAGE_0> and <IMAGE_1> into a polished product poster",
		"grok-imagine-image",
		xai.WithImageFileIDs("file-reference-1"),
		xai.WithImageURLs("https://example.com/reference-2.png"),
		xai.WithImageStorageOptions(
			xai.ImageStorage("poster.png", xai.WithStorageExpiresAfter(7200), xai.WithPublicURL(86400)),
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	if publicURL := edited.PublicURL(); publicURL != "" {
		fmt.Printf("stored public URL: %s\n", publicURL)
	}
}
