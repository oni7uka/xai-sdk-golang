package main

import (
	"context"
	"fmt"
	"log"
	"time"

	xai "github.com/xai-org/xai-sdk-golang"
)

type receipt struct {
	Date         time.Time     `json:"date"`
	Items        []receiptItem `json:"items"`
	Currency     string        `json:"currency"`
	TotalInCents int           `json:"total_in_cents"`
}

type receiptItem struct {
	Name         string `json:"name"`
	Quantity     int    `json:"quantity"`
	PriceInCents int    `json:"price_in_cents"`
}

func main() {
	ctx := context.Background()
	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	chat, err := client.Chat.Create(
		"grok-4.20",
		xai.WithMessages(xai.System("You are an expert at extracting receipt information.")),
	)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := chat.Append(xai.User(
		"Extract the information contained in this receipt.",
		xai.Image("https://images.pexels.com/photos/13431759/pexels-photo-13431759.jpeg", xai.WithImageDetail(xai.ImageDetailHigh)),
	)); err != nil {
		log.Fatal(err)
	}

	var parsed receipt
	response, err := chat.Parse(ctx, &parsed)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(response.Content())
	for _, item := range parsed.Items {
		fmt.Printf("%dx %s - %.2f %s\n", item.Quantity, item.Name, float64(item.PriceInCents)/100, parsed.Currency)
	}
	fmt.Printf("Total: %.2f %s\n", float64(parsed.TotalInCents)/100, parsed.Currency)
}
