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

	file, err := client.Files.Upload(
		ctx,
		xai.FilePath("document.pdf"),
		xai.WithFileExpiresAfter(24*time.Hour),
		xai.WithFileProgress(func(uploaded, total int64) {
			fmt.Printf("uploaded %d/%d bytes\n", uploaded, total)
		}),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("uploaded file: %s (%s)\n", file.GetId(), file.GetFilename())

	publicURL, err := client.Files.CreatePublicURL(ctx, file.GetId(), xai.WithFilePublicURLExpiresAfter(2*time.Hour))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("public URL: %s\n", publicURL.GetPublicUrl())

	content, err := client.Files.Content(ctx, file.GetId())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("downloaded %d bytes\n", len(content))
}
