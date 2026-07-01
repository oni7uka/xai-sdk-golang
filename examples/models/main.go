package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	xai "github.com/xai-org/xai-sdk-golang"
	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func main() {
	operation := flag.String("operation", "list", "Operation to perform: list or get.")
	modelType := flag.String("model-type", "language", "Model type: language, embedding, or image.")
	modelName := flag.String("model-name", "", "Model name to get.")
	flag.Parse()

	ctx := context.Background()
	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	switch {
	case *operation == "list" && *modelType == "language":
		models, err := client.Models.ListLanguageModels(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, model := range models {
			printLanguageModel(model)
		}
	case *operation == "list" && *modelType == "embedding":
		models, err := client.Models.ListEmbeddingModels(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, model := range models {
			printEmbeddingModel(model)
		}
	case *operation == "list" && *modelType == "image":
		models, err := client.Models.ListImageGenerationModels(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, model := range models {
			printImageGenerationModel(model)
		}
	case *operation == "get" && *modelType == "language" && *modelName != "":
		model, err := client.Models.GetLanguageModel(ctx, *modelName)
		if err != nil {
			log.Fatal(err)
		}
		printLanguageModel(model)
	case *operation == "get" && *modelType == "embedding" && *modelName != "":
		model, err := client.Models.GetEmbeddingModel(ctx, *modelName)
		if err != nil {
			log.Fatal(err)
		}
		printEmbeddingModel(model)
	case *operation == "get" && *modelType == "image" && *modelName != "":
		model, err := client.Models.GetImageGenerationModel(ctx, *modelName)
		if err != nil {
			log.Fatal(err)
		}
		printImageGenerationModel(model)
	default:
		log.Fatal("unexpected arguments")
	}
}

func printLanguageModel(model *xaipb.LanguageModel) {
	fmt.Printf("Model name: %s\n", model.GetName())
	fmt.Printf("Aliases: %v\n", model.GetAliases())
	fmt.Printf("Version: %s\n", model.GetVersion())
	fmt.Printf("Input modalities: %v\n", model.GetInputModalities())
	fmt.Printf("Output modalities: %v\n", model.GetOutputModalities())
	fmt.Printf("Prompt text token price: %d\n", model.GetPromptTextTokenPrice())
	fmt.Printf("Prompt image token price: %d\n", model.GetPromptImageTokenPrice())
	fmt.Printf("Cached prompt token price: %d\n", model.GetCachedPromptTokenPrice())
	fmt.Printf("Completion text token price: %d\n", model.GetCompletionTextTokenPrice())
	fmt.Printf("Search price: %d\n", model.GetSearchPrice())
	fmt.Printf("Created: %v\n", model.GetCreated())
	fmt.Printf("Max prompt length: %d\n", model.GetMaxPromptLength())
	fmt.Printf("System fingerprint: %s\n", model.GetSystemFingerprint())
}

func printEmbeddingModel(model *xaipb.EmbeddingModel) {
	fmt.Printf("Model name: %s\n", model.GetName())
	fmt.Printf("Aliases: %v\n", model.GetAliases())
	fmt.Printf("Version: %s\n", model.GetVersion())
	fmt.Printf("Input modalities: %v\n", model.GetInputModalities())
	fmt.Printf("Output modalities: %v\n", model.GetOutputModalities())
	fmt.Printf("Prompt text token price: %d\n", model.GetPromptTextTokenPrice())
	fmt.Printf("Prompt image token price: %d\n", model.GetPromptImageTokenPrice())
	fmt.Printf("Created: %v\n", model.GetCreated())
	fmt.Printf("System fingerprint: %s\n", model.GetSystemFingerprint())
}

func printImageGenerationModel(model *xaipb.ImageGenerationModel) {
	fmt.Printf("Model name: %s\n", model.GetName())
	fmt.Printf("Aliases: %v\n", model.GetAliases())
	fmt.Printf("Version: %s\n", model.GetVersion())
	fmt.Printf("Input modalities: %v\n", model.GetInputModalities())
	fmt.Printf("Output modalities: %v\n", model.GetOutputModalities())
	fmt.Printf("Image price: %d\n", model.GetImagePrice())
	fmt.Printf("Created: %v\n", model.GetCreated())
	fmt.Printf("Max prompt length: %d\n", model.GetMaxPromptLength())
	fmt.Printf("System fingerprint: %s\n", model.GetSystemFingerprint())
}
