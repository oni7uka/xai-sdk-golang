package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	xai "github.com/xai-org/xai-sdk-golang"
)

type weatherArgs struct {
	City  string `json:"city"`
	Units string `json:"units"`
}

func main() {
	ctx := context.Background()
	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	weatherTool, err := xai.Tool("get_weather", "Get the weather for a city.", map[string]any{
		"type": "object",
		"properties": map[string]any{
			"city":  map[string]any{"type": "string", "description": "The city name."},
			"units": map[string]any{"type": "string", "enum": []string{"C", "F"}},
		},
		"required": []string{"city", "units"},
	})
	if err != nil {
		log.Fatal(err)
	}

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		xai.WithMessages(
			xai.System("You are a helpful assistant that can answer questions and help with tasks."),
			xai.User("What is the weather in Tokyo in C?"),
		),
		xai.WithTools(weatherTool),
	)
	if err != nil {
		log.Fatal(err)
	}

	response, err := chat.Sample(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := chat.Append(response); err != nil {
		log.Fatal(err)
	}

	for _, toolCall := range response.ToolCalls() {
		var args weatherArgs
		if err := json.Unmarshal([]byte(toolCall.GetFunction().GetArguments()), &args); err != nil {
			log.Fatal(err)
		}
		if _, err := chat.Append(xai.ToolResult(getWeather(args))); err != nil {
			log.Fatal(err)
		}
	}

	finalResponse, err := chat.Sample(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(finalResponse.Content())
}

func getWeather(args weatherArgs) string {
	temperature := 20
	if args.Units == "F" {
		temperature = 68
	}
	return fmt.Sprintf("The weather in %s is sunny at a temperature of %d %s.", args.City, temperature, args.Units)
}
