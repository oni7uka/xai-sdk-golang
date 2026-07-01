package xai

import (
	"context"
	"net"
	"reflect"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestModelsServiceListsAndGetsModels(t *testing.T) {
	server := newModelsTokenizeBufconnServer(t)
	defer server.close()

	client := newModelsTokenizeTestClient(t, server)
	defer client.Close()

	languageModels, err := client.Models.ListLanguageModels(context.Background())
	if err != nil {
		t.Fatalf("ListLanguageModels() err = %v", err)
	}
	if got := modelNames(languageModels); !reflect.DeepEqual(got, []string{"grok-language"}) {
		t.Fatalf("language model names = %v, want [grok-language]", got)
	}

	languageModel, err := client.Models.GetLanguageModel(context.Background(), "grok-language")
	if err != nil {
		t.Fatalf("GetLanguageModel() err = %v", err)
	}
	if got := languageModel.GetName(); got != "grok-language" {
		t.Fatalf("language model name = %q, want grok-language", got)
	}

	embeddingModels, err := client.Models.ListEmbeddingModels(context.Background())
	if err != nil {
		t.Fatalf("ListEmbeddingModels() err = %v", err)
	}
	if got := embeddingModelNames(embeddingModels); !reflect.DeepEqual(got, []string{"grok-embedding"}) {
		t.Fatalf("embedding model names = %v, want [grok-embedding]", got)
	}

	embeddingModel, err := client.Models.GetEmbeddingModel(context.Background(), "grok-embedding")
	if err != nil {
		t.Fatalf("GetEmbeddingModel() err = %v", err)
	}
	if got := embeddingModel.GetName(); got != "grok-embedding" {
		t.Fatalf("embedding model name = %q, want grok-embedding", got)
	}

	imageModels, err := client.Models.ListImageGenerationModels(context.Background())
	if err != nil {
		t.Fatalf("ListImageGenerationModels() err = %v", err)
	}
	if got := imageGenerationModelNames(imageModels); !reflect.DeepEqual(got, []string{"grok-image"}) {
		t.Fatalf("image model names = %v, want [grok-image]", got)
	}

	imageModel, err := client.Models.GetImageGenerationModel(context.Background(), "grok-image")
	if err != nil {
		t.Fatalf("GetImageGenerationModel() err = %v", err)
	}
	if got := imageModel.GetName(); got != "grok-image" {
		t.Fatalf("image model name = %q, want grok-image", got)
	}

	if got := server.requestedModelNames; !reflect.DeepEqual(got, []string{"grok-language", "grok-embedding", "grok-image"}) {
		t.Fatalf("requested model names = %v, want all GetModelRequest names", got)
	}
}

func TestTokenizeServiceTokenizesText(t *testing.T) {
	server := newModelsTokenizeBufconnServer(t)
	defer server.close()

	client := newModelsTokenizeTestClient(t, server)
	defer client.Close()

	tokens, err := client.Tokenize.Text(context.Background(), "hello world", "grok-language")
	if err != nil {
		t.Fatalf("Tokenize.Text() err = %v", err)
	}

	if got := tokenIDs(tokens); !reflect.DeepEqual(got, []uint32{101, 202}) {
		t.Fatalf("token ids = %v, want [101 202]", got)
	}
	if server.tokenizeText != "hello world" {
		t.Fatalf("tokenize text = %q, want hello world", server.tokenizeText)
	}
	if server.tokenizeModel != "grok-language" {
		t.Fatalf("tokenize model = %q, want grok-language", server.tokenizeModel)
	}
}

func TestModelsAndTokenizeRecordPythonResourceSpans(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newModelsTokenizeBufconnServer(t)
	defer server.close()

	client := newModelsTokenizeTestClient(t, server)
	defer client.Close()

	if _, err := client.Models.ListLanguageModels(context.Background()); err != nil {
		t.Fatalf("ListLanguageModels() err = %v", err)
	}
	if _, err := client.Models.GetLanguageModel(context.Background(), "grok-language"); err != nil {
		t.Fatalf("GetLanguageModel() err = %v", err)
	}
	if _, err := client.Models.ListEmbeddingModels(context.Background()); err != nil {
		t.Fatalf("ListEmbeddingModels() err = %v", err)
	}
	if _, err := client.Models.GetEmbeddingModel(context.Background(), "grok-embedding"); err != nil {
		t.Fatalf("GetEmbeddingModel() err = %v", err)
	}
	if _, err := client.Models.ListImageGenerationModels(context.Background()); err != nil {
		t.Fatalf("ListImageGenerationModels() err = %v", err)
	}
	if _, err := client.Models.GetImageGenerationModel(context.Background(), "grok-image"); err != nil {
		t.Fatalf("GetImageGenerationModel() err = %v", err)
	}
	if _, err := client.Tokenize.Text(context.Background(), "hello world", "grok-language"); err != nil {
		t.Fatalf("Tokenize.Text() err = %v", err)
	}

	for _, spanName := range []string{
		"list_language_models",
		"get_language_model grok-language",
		"list_embedding_models",
		"get_embedding_model grok-embedding",
		"list_image_generation_models",
		"get_image_generation_model grok-image",
		"tokenize_text grok-language",
	} {
		findSpanByName(t, exporter.GetSpans(), spanName)
	}
	for spanName, wantModel := range map[string]string{
		"get_language_model grok-language":      "grok-language",
		"get_embedding_model grok-embedding":    "grok-embedding",
		"get_image_generation_model grok-image": "grok-image",
		"tokenize_text grok-language":           "grok-language",
	} {
		attrs := spanAttributes(findSpanByName(t, exporter.GetSpans(), spanName))
		if got := attrs["gen_ai.request.model"]; got != wantModel {
			t.Fatalf("%s gen_ai.request.model = %#v, want %q", spanName, got, wantModel)
		}
	}
}

func newModelsTokenizeTestClient(t *testing.T, server *modelsTokenizeBufconnServer) *Client {
	t.Helper()
	client, err := NewClient(
		WithAPIKey("test-key"),
		WithHost(server.target),
		WithInsecure(),
		WithDialOption(grpc.WithContextDialer(server.dialer)),
	)
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	return client
}

type modelsTokenizeBufconnServer struct {
	xaipb.UnimplementedModelsServer
	xaipb.UnimplementedTokenizeServer

	listener *bufconn.Listener
	server   *grpc.Server
	target   string

	requestedModelNames []string
	tokenizeText        string
	tokenizeModel       string
}

func newModelsTokenizeBufconnServer(t *testing.T) *modelsTokenizeBufconnServer {
	t.Helper()
	s := &modelsTokenizeBufconnServer{
		listener: bufconn.Listen(1024 * 1024),
		target:   "passthrough:///xai-models-tokenize-test",
	}
	s.server = grpc.NewServer()
	xaipb.RegisterModelsServer(s.server, s)
	xaipb.RegisterTokenizeServer(s.server, s)
	go func() {
		if err := s.server.Serve(s.listener); err != nil {
			t.Errorf("bufconn server exited: %v", err)
		}
	}()
	return s
}

func (s *modelsTokenizeBufconnServer) close() {
	s.server.Stop()
	_ = s.listener.Close()
}

func (s *modelsTokenizeBufconnServer) dialer(ctx context.Context, _ string) (net.Conn, error) {
	return s.listener.DialContext(ctx)
}

func (s *modelsTokenizeBufconnServer) ListLanguageModels(context.Context, *emptypb.Empty) (*xaipb.ListLanguageModelsResponse, error) {
	return &xaipb.ListLanguageModelsResponse{
		Models: []*xaipb.LanguageModel{{Name: "grok-language"}},
	}, nil
}

func (s *modelsTokenizeBufconnServer) GetLanguageModel(_ context.Context, req *xaipb.GetModelRequest) (*xaipb.LanguageModel, error) {
	s.requestedModelNames = append(s.requestedModelNames, req.GetName())
	return &xaipb.LanguageModel{Name: req.GetName()}, nil
}

func (s *modelsTokenizeBufconnServer) ListEmbeddingModels(context.Context, *emptypb.Empty) (*xaipb.ListEmbeddingModelsResponse, error) {
	return &xaipb.ListEmbeddingModelsResponse{
		Models: []*xaipb.EmbeddingModel{{Name: "grok-embedding"}},
	}, nil
}

func (s *modelsTokenizeBufconnServer) GetEmbeddingModel(_ context.Context, req *xaipb.GetModelRequest) (*xaipb.EmbeddingModel, error) {
	s.requestedModelNames = append(s.requestedModelNames, req.GetName())
	return &xaipb.EmbeddingModel{Name: req.GetName()}, nil
}

func (s *modelsTokenizeBufconnServer) ListImageGenerationModels(context.Context, *emptypb.Empty) (*xaipb.ListImageGenerationModelsResponse, error) {
	return &xaipb.ListImageGenerationModelsResponse{
		Models: []*xaipb.ImageGenerationModel{{Name: "grok-image"}},
	}, nil
}

func (s *modelsTokenizeBufconnServer) GetImageGenerationModel(_ context.Context, req *xaipb.GetModelRequest) (*xaipb.ImageGenerationModel, error) {
	s.requestedModelNames = append(s.requestedModelNames, req.GetName())
	return &xaipb.ImageGenerationModel{Name: req.GetName()}, nil
}

func (s *modelsTokenizeBufconnServer) TokenizeText(_ context.Context, req *xaipb.TokenizeTextRequest) (*xaipb.TokenizeTextResponse, error) {
	s.tokenizeText = req.GetText()
	s.tokenizeModel = req.GetModel()
	return &xaipb.TokenizeTextResponse{
		Tokens: []*xaipb.Token{
			{TokenId: 101, StringToken: "hello"},
			{TokenId: 202, StringToken: " world"},
		},
		Model: req.GetModel(),
	}, nil
}

func modelNames(models []*xaipb.LanguageModel) []string {
	names := make([]string, 0, len(models))
	for _, model := range models {
		names = append(names, model.GetName())
	}
	return names
}

func embeddingModelNames(models []*xaipb.EmbeddingModel) []string {
	names := make([]string, 0, len(models))
	for _, model := range models {
		names = append(names, model.GetName())
	}
	return names
}

func imageGenerationModelNames(models []*xaipb.ImageGenerationModel) []string {
	names := make([]string, 0, len(models))
	for _, model := range models {
		names = append(names, model.GetName())
	}
	return names
}

func tokenIDs(tokens []*xaipb.Token) []uint32 {
	ids := make([]uint32, 0, len(tokens))
	for _, token := range tokens {
		ids = append(ids, token.GetTokenId())
	}
	return ids
}
