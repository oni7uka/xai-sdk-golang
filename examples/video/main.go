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

	response, err := client.Video.Generate(
		ctx,
		"A timelapse of clouds moving over a quiet coastline",
		"grok-imagine-video",
		xai.WithVideoDuration(8),
		xai.WithVideoAspectRatio(xai.VideoAspectRatio16x9),
		xai.WithVideoResolution(xai.VideoResolution720P),
		xai.WithVideoStorageOptions(
			xai.ImageStorage("coastline.mp4", xai.WithStorageExpiresAfter(7200), xai.WithPublicURL(86400)),
		),
		xai.WithVideoPollInterval(time.Second),
		xai.WithVideoPollTimeout(10*time.Minute),
	)
	if err != nil {
		log.Fatal(err)
	}

	url, err := response.URL()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("generated video: %s\n", url)
	fmt.Printf("duration: %ds\n", response.Duration())
	if cost := response.CostUSD(); cost != nil {
		fmt.Printf("cost: $%.4f\n", *cost)
	}

	extended, err := client.Video.Extend(
		ctx,
		"The camera slowly pulls back as the sun sets",
		"grok-imagine-video",
		xai.WithVideoURL(url),
		xai.WithVideoDuration(6),
		xai.WithVideoPollInterval(time.Second),
		xai.WithVideoPollTimeout(10*time.Minute),
	)
	if err != nil {
		log.Fatal(err)
	}

	extendedURL, err := extended.URL()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("extended video: %s\n", extendedURL)
}
