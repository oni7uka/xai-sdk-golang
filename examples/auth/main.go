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

	apiKeyInfo, err := client.Auth.GetAPIKeyInfo(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("--- API key info ---")
	fmt.Printf("redacted_api_key: %s\n", apiKeyInfo.GetRedactedApiKey())
	fmt.Printf("user_id: %s\n", apiKeyInfo.GetUserId())
	fmt.Printf("name: %s\n", apiKeyInfo.GetName())
	fmt.Printf("create_time: %v\n", apiKeyInfo.GetCreateTime())
	fmt.Printf("modify_time: %v\n", apiKeyInfo.GetModifyTime())
	fmt.Printf("modified_by: %s\n", apiKeyInfo.GetModifiedBy())
	fmt.Printf("team_id: %s\n", apiKeyInfo.GetTeamId())
	fmt.Printf("acls: %v\n", apiKeyInfo.GetAcls())
	fmt.Printf("api_key_id: %s\n", apiKeyInfo.GetApiKeyId())
	fmt.Printf("api_key_blocked: %t\n", apiKeyInfo.GetApiKeyBlocked())
	fmt.Printf("team_blocked: %t\n", apiKeyInfo.GetTeamBlocked())
	fmt.Printf("disabled: %t\n", apiKeyInfo.GetDisabled())
}
