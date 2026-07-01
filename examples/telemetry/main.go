package main

import (
	"context"
	"log"
	"os"

	xai "github.com/xai-org/xai-sdk-golang"
)

func main() {
	ctx := context.Background()

	shutdown, err := xai.SetupTelemetry(ctx, xai.WithConsoleExporter(os.Stdout))
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown(ctx)

	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	info, err := client.Auth.GetAPIKeyInfo(ctx)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("api key: %s", info.GetApiKeyId())
}
