package xai

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
)

func TestChatCreateBuildsMutableRequest(t *testing.T) {
	client := &Client{Chat: newChatService(nil)}

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		WithMessages(
			System("You are helpful."),
			User("Describe this image: ", Image("https://example.com/cat.png")),
			ToolResult("sunny", WithToolCallID("call-1")),
		),
		WithUser("end-user-1"),
		WithTemperature(0.7),
		WithReasoningEffort(ReasoningEffortMedium),
	)
	if err != nil {
		t.Fatalf("Chat.Create() err = %v", err)
	}

	req := chat.Raw()
	if req.GetModel() != "grok-4.20-non-reasoning" {
		t.Fatalf("model = %q, want grok-4.20-non-reasoning", req.GetModel())
	}
	if req.GetUser() != "end-user-1" {
		t.Fatalf("user = %q, want end-user-1", req.GetUser())
	}
	if req.Temperature == nil || req.GetTemperature() != float32(0.7) {
		t.Fatalf("temperature = %v, want 0.7", req.Temperature)
	}
	if req.ReasoningEffort == nil || req.GetReasoningEffort() != xaipb.ReasoningEffort_EFFORT_MEDIUM {
		t.Fatalf("reasoning effort = %v, want medium", req.ReasoningEffort)
	}
	if len(req.GetMessages()) != 3 {
		t.Fatalf("messages length = %d, want 3", len(req.GetMessages()))
	}

	system := req.GetMessages()[0]
	if system.GetRole() != xaipb.MessageRole_ROLE_SYSTEM {
		t.Fatalf("system role = %v, want ROLE_SYSTEM", system.GetRole())
	}
	if got := system.GetContent()[0].GetText(); got != "You are helpful." {
		t.Fatalf("system text = %q, want helpful prompt", got)
	}

	user := req.GetMessages()[1]
	if user.GetRole() != xaipb.MessageRole_ROLE_USER {
		t.Fatalf("user role = %v, want ROLE_USER", user.GetRole())
	}
	if got := user.GetContent()[0].GetText(); got != "Describe this image: " {
		t.Fatalf("user text = %q, want image prefix", got)
	}
	image := user.GetContent()[1].GetImageUrl()
	if image.GetImageUrl() != "https://example.com/cat.png" {
		t.Fatalf("image url = %q, want example image", image.GetImageUrl())
	}
	if image.GetDetail() != xaipb.ImageDetail_DETAIL_AUTO {
		t.Fatalf("image detail = %v, want auto", image.GetDetail())
	}

	toolResult := req.GetMessages()[2]
	if toolResult.GetRole() != xaipb.MessageRole_ROLE_TOOL {
		t.Fatalf("tool result role = %v, want ROLE_TOOL", toolResult.GetRole())
	}
	if got := toolResult.GetContent()[0].GetText(); got != "sunny" {
		t.Fatalf("tool result text = %q, want sunny", got)
	}
	if toolResult.GetToolCallId() != "call-1" {
		t.Fatalf("tool call id = %q, want call-1", toolResult.GetToolCallId())
	}

	if _, err := chat.Append(User("Next turn")); err != nil {
		t.Fatalf("Append() err = %v", err)
	}
	if got := chat.Raw().GetMessages()[3].GetContent()[0].GetText(); got != "Next turn" {
		t.Fatalf("appended message text = %q, want Next turn", got)
	}
}

func TestMessageHelpersReturnErrorsForUnsupportedContent(t *testing.T) {
	helpers := []struct {
		name string
		fn   func(...any) (*xaipb.Message, error)
		role xaipb.MessageRole
	}{
		{name: "UserE", fn: UserE, role: xaipb.MessageRole_ROLE_USER},
		{name: "AssistantE", fn: AssistantE, role: xaipb.MessageRole_ROLE_ASSISTANT},
		{name: "SystemE", fn: SystemE, role: xaipb.MessageRole_ROLE_SYSTEM},
		{name: "DeveloperE", fn: DeveloperE, role: xaipb.MessageRole_ROLE_DEVELOPER},
	}

	for _, helper := range helpers {
		t.Run(helper.name, func(t *testing.T) {
			msg, err := helper.fn("hello", 42)
			if !errors.Is(err, ErrInvalidOption) {
				t.Fatalf("%s() err = %v, want ErrInvalidOption", helper.name, err)
			}
			if msg != nil {
				t.Fatalf("%s() message = %v, want nil", helper.name, msg)
			}

			msg, err = helper.fn("hello")
			if err != nil {
				t.Fatalf("%s() valid content err = %v", helper.name, err)
			}
			if msg.GetRole() != helper.role {
				t.Fatalf("%s() role = %v, want %v", helper.name, msg.GetRole(), helper.role)
			}
			if got := msg.GetContent()[0].GetText(); got != "hello" {
				t.Fatalf("%s() text = %q, want hello", helper.name, got)
			}
		})
	}
}

func TestMustMessageHelperPanicsForUnsupportedContent(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("MustUser() did not panic for unsupported content")
		}
	}()

	MustUser(42)
}

func TestChatHelpersBuildFileAndToolProtos(t *testing.T) {
	fileByID, err := File(FileID("file-123"))
	if err != nil {
		t.Fatalf("File(FileID) err = %v", err)
	}
	if got := fileByID.GetFile().GetFileId(); got != "file-123" {
		t.Fatalf("file id = %q, want file-123", got)
	}

	inlineFile, err := File(FileData([]byte("pdf")), WithFilename("doc.pdf"), WithMIMEType("application/pdf"))
	if err != nil {
		t.Fatalf("File(FileData) err = %v", err)
	}
	if got := string(inlineFile.GetFile().GetData()); got != "pdf" {
		t.Fatalf("file data = %q, want pdf", got)
	}
	if got := inlineFile.GetFile().GetFilename(); got != "doc.pdf" {
		t.Fatalf("filename = %q, want doc.pdf", got)
	}
	if got := inlineFile.GetFile().GetMimeType(); got != "application/pdf" {
		t.Fatalf("mime type = %q, want application/pdf", got)
	}

	if _, err := File(FileID("file-123"), FileURL("https://example.com/doc.pdf")); !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("File with two sources err = %v, want ErrInvalidOption", err)
	}
	if _, err := File(FileID("file-123"), WithFilename("doc.pdf")); !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("FileID with filename err = %v, want ErrInvalidOption", err)
	}

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"city": map[string]any{"type": "string"},
		},
	}
	weather, err := Tool("get_weather", "Get weather.", schema)
	if err != nil {
		t.Fatalf("Tool() err = %v", err)
	}
	function := weather.GetFunction()
	if function.GetName() != "get_weather" {
		t.Fatalf("function name = %q, want get_weather", function.GetName())
	}
	var parameters map[string]any
	if err := json.Unmarshal([]byte(function.GetParameters()), &parameters); err != nil {
		t.Fatalf("tool parameters are not JSON: %v", err)
	}
	if parameters["type"] != "object" {
		t.Fatalf("tool parameter type = %v, want object", parameters["type"])
	}

	choice := RequiredTool("get_weather")
	if choice.GetFunctionName() != "get_weather" {
		t.Fatalf("required tool function = %q, want get_weather", choice.GetFunctionName())
	}
}

func TestChatCreateMapsEveryPythonCreateSetting(t *testing.T) {
	client := &Client{Chat: newChatService(nil)}
	tool, err := Tool("get_weather", "Get weather.", map[string]any{"type": "object"})
	if err != nil {
		t.Fatalf("Tool() err = %v", err)
	}
	schema := `{"type":"object","properties":{"answer":{"type":"string"}}}`

	chat, err := client.Chat.Create(
		"grok-4.20-non-reasoning",
		WithConversationID("conversation-1"),
		WithMessages(User("hello")),
		WithUser("end-user-1"),
		WithN(2),
		WithMaxTokens(128),
		WithSeed(42),
		WithStop("END", "STOP"),
		WithTemperature(0.25),
		WithTopP(0.9),
		WithLogprobs(true),
		WithTopLogprobs(4),
		WithTools(tool),
		WithToolMode(ToolModeRequired),
		WithParallelToolCalls(false),
		WithResponseFormat(&xaipb.ResponseFormat{FormatType: xaipb.FormatType_FORMAT_TYPE_JSON_SCHEMA, Schema: &schema}),
		WithFrequencyPenalty(0.1),
		WithPresencePenalty(0.2),
		WithReasoningEffort(ReasoningEffortHigh),
		WithSearchParameters(&xaipb.SearchParameters{ReturnCitations: true}),
		WithStoreMessages(true),
		WithPreviousResponseID("resp-1"),
		WithUseEncryptedContent(true),
		WithMaxTurns(3),
		WithInclude(IncludeInlineCitations, IncludeVerboseStreaming),
		WithAgentCountValue(16),
		WithBatchRequestID("batch-req-1"),
		WithServiceTier(ServiceTierPriority),
	)
	if err != nil {
		t.Fatalf("Chat.Create() err = %v", err)
	}

	if chat.ConversationID() != "conversation-1" {
		t.Fatalf("conversation id = %q, want conversation-1", chat.ConversationID())
	}
	if chat.BatchRequestID() != "batch-req-1" {
		t.Fatalf("batch request id = %q, want batch-req-1", chat.BatchRequestID())
	}

	req := chat.Raw()
	if req.GetModel() != "grok-4.20-non-reasoning" {
		t.Fatalf("model = %q, want grok-4.20-non-reasoning", req.GetModel())
	}
	if len(req.GetMessages()) != 1 || req.GetMessages()[0].GetContent()[0].GetText() != "hello" {
		t.Fatalf("messages = %v, want one hello user message", req.GetMessages())
	}
	if req.GetUser() != "end-user-1" {
		t.Fatalf("user = %q, want end-user-1", req.GetUser())
	}
	if req.N == nil || req.GetN() != 2 {
		t.Fatalf("n = %v, want 2", req.N)
	}
	if req.MaxTokens == nil || req.GetMaxTokens() != 128 {
		t.Fatalf("max tokens = %v, want 128", req.MaxTokens)
	}
	if req.Seed == nil || req.GetSeed() != 42 {
		t.Fatalf("seed = %v, want 42", req.Seed)
	}
	if got := req.GetStop(); !reflect.DeepEqual(got, []string{"END", "STOP"}) {
		t.Fatalf("stop = %v, want [END STOP]", got)
	}
	if req.Temperature == nil || req.GetTemperature() != float32(0.25) {
		t.Fatalf("temperature = %v, want 0.25", req.Temperature)
	}
	if req.TopP == nil || req.GetTopP() != float32(0.9) {
		t.Fatalf("top p = %v, want 0.9", req.TopP)
	}
	if !req.GetLogprobs() {
		t.Fatal("logprobs = false, want true")
	}
	if req.TopLogprobs == nil || req.GetTopLogprobs() != 4 {
		t.Fatalf("top logprobs = %v, want 4", req.TopLogprobs)
	}
	if len(req.GetTools()) != 1 || req.GetTools()[0].GetFunction().GetName() != "get_weather" {
		t.Fatalf("tools = %v, want get_weather function tool", req.GetTools())
	}
	if req.GetToolChoice().GetMode() != xaipb.ToolMode_TOOL_MODE_REQUIRED {
		t.Fatalf("tool mode = %v, want required", req.GetToolChoice().GetMode())
	}
	if req.ParallelToolCalls == nil || req.GetParallelToolCalls() {
		t.Fatalf("parallel tool calls = %v, want false", req.ParallelToolCalls)
	}
	if req.GetResponseFormat().GetFormatType() != xaipb.FormatType_FORMAT_TYPE_JSON_SCHEMA {
		t.Fatalf("response format = %v, want json schema", req.GetResponseFormat().GetFormatType())
	}
	if req.GetResponseFormat().GetSchema() != schema {
		t.Fatalf("response schema = %q, want schema", req.GetResponseFormat().GetSchema())
	}
	if req.FrequencyPenalty == nil || req.GetFrequencyPenalty() != float32(0.1) {
		t.Fatalf("frequency penalty = %v, want 0.1", req.FrequencyPenalty)
	}
	if req.PresencePenalty == nil || req.GetPresencePenalty() != float32(0.2) {
		t.Fatalf("presence penalty = %v, want 0.2", req.PresencePenalty)
	}
	if req.ReasoningEffort == nil || req.GetReasoningEffort() != xaipb.ReasoningEffort_EFFORT_HIGH {
		t.Fatalf("reasoning effort = %v, want high", req.ReasoningEffort)
	}
	if req.SearchParameters == nil || !req.GetSearchParameters().GetReturnCitations() {
		t.Fatalf("search parameters = %v, want return citations", req.SearchParameters)
	}
	if !req.GetStoreMessages() {
		t.Fatal("store messages = false, want true")
	}
	if req.PreviousResponseId == nil || req.GetPreviousResponseId() != "resp-1" {
		t.Fatalf("previous response id = %v, want resp-1", req.PreviousResponseId)
	}
	if !req.GetUseEncryptedContent() {
		t.Fatal("use encrypted content = false, want true")
	}
	if req.MaxTurns == nil || req.GetMaxTurns() != 3 {
		t.Fatalf("max turns = %v, want 3", req.MaxTurns)
	}
	if got := req.GetInclude(); !reflect.DeepEqual(got, []xaipb.IncludeOption{
		xaipb.IncludeOption_INCLUDE_OPTION_INLINE_CITATIONS,
		xaipb.IncludeOption_INCLUDE_OPTION_VERBOSE_STREAMING,
	}) {
		t.Fatalf("include = %v, want inline citations and verbose streaming", got)
	}
	if req.AgentCount == nil || req.GetAgentCount() != xaipb.AgentCount_AGENT_COUNT_16 {
		t.Fatalf("agent count = %v, want 16", req.AgentCount)
	}
	if req.GetServiceTier() != xaipb.ServiceTier_SERVICE_TIER_PRIORITY {
		t.Fatalf("service tier = %v, want priority", req.GetServiceTier())
	}
}

func TestChatCreateRejectsInvalidAgentCountValue(t *testing.T) {
	client := &Client{Chat: newChatService(nil)}

	_, err := client.Chat.Create("grok-4.20-non-reasoning", WithAgentCountValue(8))
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("Chat.Create() err = %v, want ErrInvalidOption", err)
	}
}
