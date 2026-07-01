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

	collection, err := client.Collections.Create(
		ctx,
		"knowledge-base",
		xai.WithCollectionModelName("text-embedding-model"),
		xai.WithCollectionMetric(xai.HNSWMetricCosine),
		xai.WithCollectionDescription("Team documents and notes"),
		xai.WithCollectionChunkConfiguration(
			xai.ChunkByTokens(512, 64, "cl100k_base", xai.WithChunkStripWhitespace()),
		),
		xai.WithCollectionFieldDefinitions(
			xai.CollectionField("title", xai.WithFieldRequired(), xai.WithFieldInjectIntoChunk()),
			xai.CollectionField("source", xai.WithFieldDescription("Original document source")),
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("created collection: %s\n", collection.GetCollectionId())

	document, err := client.Collections.UploadDocument(
		ctx,
		collection.GetCollectionId(),
		xai.FileBytes("runbook.txt", []byte("Deployment checklist and rollback notes.")),
		xai.WithDocumentFields(map[string]string{"title": "Runbook", "source": "example"}),
		xai.WithDocumentWaitForIndexing(
			xai.WithPollInterval(10*time.Second),
			xai.WithPollTimeout(2*time.Minute),
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("indexed document: %s\n", document.GetFileMetadata().GetFileId())

	results, err := client.Collections.Search(
		ctx,
		"deployment checklist",
		[]string{collection.GetCollectionId()},
		xai.WithCollectionSearchLimit(5),
		xai.WithCollectionSearchRetrievalMode(xai.HybridRetrieval()),
	)
	if err != nil {
		log.Fatal(err)
	}

	for _, match := range results.GetMatches() {
		fmt.Printf("%s: %.3f %s\n", match.GetFileId(), match.GetScore(), match.GetChunkContent())
	}
}
