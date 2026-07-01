package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	xai "github.com/xai-org/xai-sdk-golang"
)

func main() {
	ctx := context.Background()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter a prompt: ")
	prompt, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	prompt = strings.TrimSpace(prompt)

	client, err := xai.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	tokens, err := client.Tokenize.Text(ctx, prompt, "grok-4.20-non-reasoning")
	if err != nil {
		log.Fatal(err)
	}

	for _, token := range tokens {
		fmt.Printf("Token ID: %d\n", token.GetTokenId())
		fmt.Printf("Token Text: %s\n", token.GetStringToken())
		fmt.Printf("Token Bytes: %v\n", token.GetTokenBytes())
	}
}
