package xai

import (
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
)

func TestImagePrepareMapsRequestAndBatchID(t *testing.T) {
	service := &ImageService{}

	batch, err := service.Prepare(
		"paint a city",
		"grok-imagine-image",
		WithImageBatchRequestID("image-1"),
		WithImageFileIDs("file-1", "file-2"),
		WithImageURLs("https://example.com/ref.png"),
		WithImageUser("user-1"),
		WithImageFormat(ImageFormatBase64),
		WithImageAspectRatio(ImageAspectRatio16x9),
		WithImageResolution(ImageResolution2K),
		WithImageStorageOptions(ImageStorage("out.png", WithStorageExpiresAfter(7200), WithPublicURL(86400))),
	)
	if err != nil {
		t.Fatalf("Prepare() err = %v", err)
	}
	if got := batch.GetBatchRequestId(); got != "image-1" {
		t.Fatalf("batch request id = %q, want image-1", got)
	}
	req := batch.GetImageRequest()
	if req == nil {
		t.Fatal("batch image request is nil")
	}
	if req.GetPrompt() != "paint a city" || req.GetModel() != "grok-imagine-image" {
		t.Fatalf("prompt/model = %q/%q, want request values", req.GetPrompt(), req.GetModel())
	}
	if req.N == nil || req.GetN() != 1 {
		t.Fatalf("request n = %v, want 1", req.N)
	}
	if req.GetFormat() != xaipb.ImageFormat_IMG_FORMAT_BASE64 {
		t.Fatalf("format = %v, want base64", req.GetFormat())
	}
	if req.AspectRatio == nil || req.GetAspectRatio() != xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_16_9 {
		t.Fatalf("aspect ratio = %v, want 16:9", req.AspectRatio)
	}
	if req.Resolution == nil || req.GetResolution() != xaipb.ImageResolution_IMG_RESOLUTION_2K {
		t.Fatalf("resolution = %v, want 2k", req.Resolution)
	}
	if req.GetUser() != "user-1" {
		t.Fatalf("user = %q, want user-1", req.GetUser())
	}
	if len(req.GetImages()) != 3 {
		t.Fatalf("images len = %d, want 3", len(req.GetImages()))
	}
	if got := req.GetImages()[0].GetFileId(); got != "file-1" {
		t.Fatalf("first image file id = %q, want file-1", got)
	}
	if got := req.GetImages()[1].GetFileId(); got != "file-2" {
		t.Fatalf("second image file id = %q, want file-2", got)
	}
	if got := req.GetImages()[2].GetImageUrl(); got != "https://example.com/ref.png" {
		t.Fatalf("third image url = %q, want URL", got)
	}
	for i, image := range req.GetImages() {
		if image.GetDetail() != xaipb.ImageDetail_DETAIL_AUTO {
			t.Fatalf("image[%d] detail = %v, want auto", i, image.GetDetail())
		}
	}
	storage := req.GetStorageOptions()
	if storage == nil {
		t.Fatal("storage options are nil")
	}
	if storage.GetFilename() != "out.png" {
		t.Fatalf("storage filename = %q, want out.png", storage.GetFilename())
	}
	if storage.ExpiresAfter == nil || storage.GetExpiresAfter() != 7200 {
		t.Fatalf("storage expires_after = %v, want 7200", storage.ExpiresAfter)
	}
	if storage.GetPublicUrl() == nil || storage.GetPublicUrl().ExpiresAfter == nil || storage.GetPublicUrl().GetExpiresAfter() != 86400 {
		t.Fatalf("public url options = %v, want expiry 86400", storage.GetPublicUrl())
	}
}

func TestImagePrepareRejectsMutuallyExclusiveInputs(t *testing.T) {
	service := &ImageService{}

	tests := []struct {
		name    string
		options []ImageRequestOption
	}{
		{
			name:    "single url and single file",
			options: []ImageRequestOption{WithImageURL("https://example.com/ref.png"), WithImageFileID("file-1")},
		},
		{
			name:    "single url and multi urls",
			options: []ImageRequestOption{WithImageURL("https://example.com/ref.png"), WithImageURLs("https://example.com/other.png")},
		},
		{
			name:    "single file and multi files",
			options: []ImageRequestOption{WithImageFileID("file-1"), WithImageFileIDs("file-2")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.Prepare("prompt", "grok-imagine-image", tt.options...)
			if !errors.Is(err, ErrInvalidOption) {
				t.Fatalf("Prepare() err = %v, want ErrInvalidOption", err)
			}
		})
	}
}

func TestImageSampleCallsGenerateImageAndWrapsResponse(t *testing.T) {
	server := newImageBufconnServer(t)
	defer server.close()

	client := newImageTestClient(t, server)
	defer client.Close()

	response, err := client.Image.Sample(
		context.Background(),
		"paint a city",
		"grok-imagine-image",
		WithImageURL("https://example.com/ref.png"),
		WithImageFormat(ImageFormatBase64),
	)
	if err != nil {
		t.Fatalf("Sample() err = %v", err)
	}

	if server.request == nil {
		t.Fatal("server did not receive GenerateImage request")
	}
	if server.request.GetPrompt() != "paint a city" {
		t.Fatalf("request prompt = %q, want paint a city", server.request.GetPrompt())
	}
	if server.request.N == nil || server.request.GetN() != 1 {
		t.Fatalf("request n = %v, want 1", server.request.N)
	}
	if got := server.request.GetImage().GetImageUrl(); got != "https://example.com/ref.png" {
		t.Fatalf("request image url = %q, want ref URL", got)
	}
	if response.Raw().GetModel() != "grok-imagine-image" {
		t.Fatalf("response raw model = %q, want grok-imagine-image", response.Raw().GetModel())
	}
	if got := response.Model(); got != "grok-imagine-image" {
		t.Fatalf("response model = %q, want grok-imagine-image", got)
	}
	if cost := response.CostUSD(); cost == nil || math.Abs(*cost-0.0000000123) > 1e-18 {
		t.Fatalf("cost = %v, want 0.0000000123", cost)
	}
	if got, err := response.Base64(); err != nil || got != "data:image/jpeg;base64,aGVsbG8=" {
		t.Fatalf("Base64() = %q, %v; want encoded response", got, err)
	}
	if response.RespectModeration() != true {
		t.Fatal("RespectModeration() = false, want true")
	}
}

func TestImageSampleRecordsPythonGenAISpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newImageBufconnServer(t)
	server.response.Usage = &xaipb.SamplingUsage{
		PromptTokens:           5,
		CompletionTokens:       7,
		TotalTokens:            12,
		ReasoningTokens:        1,
		CachedPromptTextTokens: 2,
		PromptTextTokens:       3,
		PromptImageTokens:      4,
		CostInUsdTicks:         int64Ptr(1234),
	}
	server.response.Images = []*xaipb.GeneratedImage{{
		RespectModeration: true,
		FileOutput: &xaipb.FileOutput{
			FileId:         "file-1",
			PublicUrl:      stringPtr("https://public.example.com/out.png"),
			PublicUrlError: stringPtr("public warning"),
		},
		Image: &xaipb.GeneratedImage_Base64{Base64: "data:image/jpeg;base64,aGVsbG8="},
	}}
	defer server.close()

	client := newImageTestClient(t, server)
	defer client.Close()

	_, err = client.Image.Sample(
		context.Background(),
		"paint a city",
		"grok-imagine-image",
		WithImageUser("user-1"),
		WithImageFormat(ImageFormatBase64),
		WithImageAspectRatio(ImageAspectRatio9x19_5),
		WithImageResolution(ImageResolution2K),
		WithImageStorageOptions(ImageStorage("out.png", WithStorageExpiresAfter(7200), WithPublicURL(86400))),
	)
	if err != nil {
		t.Fatalf("Sample() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "image.sample grok-imagine-image")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":                      "generate_image",
		"gen_ai.provider.name":                       "xai",
		"gen_ai.output.type":                         "image",
		"gen_ai.request.model":                       "grok-imagine-image",
		"gen_ai.request.image.format":                "base64",
		"gen_ai.prompt":                              "paint a city",
		"gen_ai.request.storage":                     true,
		"gen_ai.request.storage.filename":            "out.png",
		"gen_ai.request.storage.expires_after":       int64(7200),
		"gen_ai.request.storage.public_url":          true,
		"gen_ai.request.image.count":                 int64(1),
		"gen_ai.request.image.aspect_ratio":          "9:19.5",
		"gen_ai.request.image.resolution":            "2k",
		"user_id":                                    "user-1",
		"gen_ai.response.model":                      "grok-imagine-image",
		"gen_ai.usage.input_tokens":                  int64(5),
		"gen_ai.usage.output_tokens":                 int64(7),
		"gen_ai.usage.total_tokens":                  int64(12),
		"gen_ai.usage.reasoning_tokens":              int64(1),
		"gen_ai.usage.cached_prompt_text_tokens":     int64(2),
		"gen_ai.usage.prompt_text_tokens":            int64(3),
		"gen_ai.usage.prompt_image_tokens":           int64(4),
		"gen_ai.usage.cost_in_usd_ticks":             int64(1234),
		"gen_ai.response.image.format":               "base64",
		"gen_ai.response.0.image.respect_moderation": true,
		"gen_ai.response.0.image.base64":             "data:image/jpeg;base64,aGVsbG8=",
		"gen_ai.response.0.image.file_id":            "file-1",
		"gen_ai.response.0.image.public_url":         "https://public.example.com/out.png",
		"gen_ai.response.0.image.public_url_error":   "public warning",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestImageSampleBatchReturnsIndexedResponses(t *testing.T) {
	server := newImageBufconnServer(t)
	server.response.Images = []*xaipb.GeneratedImage{
		{
			RespectModeration: true,
			Image:             &xaipb.GeneratedImage_Url{Url: "https://example.com/1.png"},
		},
		{
			RespectModeration: true,
			Image:             &xaipb.GeneratedImage_Url{Url: "https://example.com/2.png"},
		},
	}
	defer server.close()

	client := newImageTestClient(t, server)
	defer client.Close()

	responses, err := client.Image.SampleBatch(context.Background(), "prompt", "grok-imagine-image", 2)
	if err != nil {
		t.Fatalf("SampleBatch() err = %v", err)
	}
	if server.request.N == nil || server.request.GetN() != 2 {
		t.Fatalf("request n = %v, want 2", server.request.N)
	}
	if len(responses) != 2 {
		t.Fatalf("responses length = %d, want 2", len(responses))
	}
	if got, err := responses[0].URL(); err != nil || got != "https://example.com/1.png" {
		t.Fatalf("responses[0].URL() = %q, %v; want first URL", got, err)
	}
	if got, err := responses[1].URL(); err != nil || got != "https://example.com/2.png" {
		t.Fatalf("responses[1].URL() = %q, %v; want second URL", got, err)
	}
	if responses[0].Raw() != responses[1].Raw() {
		t.Fatal("sample batch responses do not share raw response")
	}
}

func TestImageSampleBatchRecordsPythonGenAISpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newImageBufconnServer(t)
	server.response.Images = []*xaipb.GeneratedImage{
		{
			RespectModeration: true,
			Image:             &xaipb.GeneratedImage_Url{Url: "https://example.com/1.png"},
		},
		{
			RespectModeration: false,
			StorageError:      stringPtr("storage failed"),
			Image:             &xaipb.GeneratedImage_Url{Url: "https://example.com/2.png"},
		},
	}
	defer server.close()

	client := newImageTestClient(t, server)
	defer client.Close()

	_, err = client.Image.SampleBatch(
		context.Background(),
		"paint two",
		"grok-imagine-image",
		2,
		WithImageFormat(ImageFormatURL),
	)
	if err != nil {
		t.Fatalf("SampleBatch() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "image.sample_batch grok-imagine-image")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":                      "generate_image",
		"gen_ai.request.image.count":                 int64(2),
		"gen_ai.response.image.format":               "url",
		"gen_ai.response.0.image.respect_moderation": true,
		"gen_ai.response.0.image.url":                "https://example.com/1.png",
		"gen_ai.response.1.image.respect_moderation": false,
		"gen_ai.response.1.image.url":                "https://example.com/2.png",
		"gen_ai.response.1.image.storage_error":      "storage failed",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestImageSampleOmitsSensitiveSpanAttributesWhenDisabled(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "true")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newImageBufconnServer(t)
	defer server.close()

	client := newImageTestClient(t, server)
	defer client.Close()

	_, err = client.Image.Sample(
		context.Background(),
		"secret image prompt",
		"grok-imagine-image",
		WithImageFormat(ImageFormatBase64),
	)
	if err != nil {
		t.Fatalf("Sample() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "image.sample grok-imagine-image")
	attrs := spanAttributes(span)
	if _, ok := attrs["gen_ai.prompt"]; ok {
		t.Fatalf("sensitive prompt attribute present: %v", attrs["gen_ai.prompt"])
	}
	if _, ok := attrs["gen_ai.response.0.image.base64"]; ok {
		t.Fatalf("sensitive base64 attribute present: %v", attrs["gen_ai.response.0.image.base64"])
	}
	if got := attrs["gen_ai.response.model"]; got != "grok-imagine-image" {
		t.Fatalf("non-sensitive response model attribute = %#v, want model", got)
	}
}

func TestImageResponseImageDecodesBase64(t *testing.T) {
	response := newImageResponse(&xaipb.ImageResponse{
		Images: []*xaipb.GeneratedImage{{
			RespectModeration: true,
			Image:             &xaipb.GeneratedImage_Base64{Base64: "data:image/jpeg;base64,aGVsbG8="},
		}},
	}, 0)

	data, err := response.Image(context.Background())
	if err != nil {
		t.Fatalf("Image() err = %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("Image() = %q, want hello", string(data))
	}
}

func TestImageResponseImageFetchesURL(t *testing.T) {
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != "XaiSdk/"+Version {
			t.Fatalf("User-Agent = %q, want XaiSdk/%s", got, Version)
		}
		_, _ = w.Write([]byte("image-bytes"))
	}))
	defer httpServer.Close()

	response := newImageResponse(&xaipb.ImageResponse{
		Images: []*xaipb.GeneratedImage{{
			RespectModeration: true,
			Image:             &xaipb.GeneratedImage_Url{Url: httpServer.URL + "/image.jpg"},
		}},
	}, 0)

	data, err := response.Image(context.Background())
	if err != nil {
		t.Fatalf("Image() err = %v", err)
	}
	if string(data) != "image-bytes" {
		t.Fatalf("Image() = %q, want image-bytes", string(data))
	}
}

func newImageTestClient(t *testing.T, server *imageBufconnServer) *Client {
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

type imageBufconnServer struct {
	xaipb.UnimplementedImageServer

	listener *bufconn.Listener
	server   *grpc.Server
	target   string

	request  *xaipb.GenerateImageRequest
	response *xaipb.ImageResponse
}

func newImageBufconnServer(t *testing.T) *imageBufconnServer {
	t.Helper()
	s := &imageBufconnServer{
		listener: bufconn.Listen(1024 * 1024),
		target:   "passthrough:///xai-image-test",
		response: &xaipb.ImageResponse{
			Model: "grok-imagine-image",
			Usage: &xaipb.SamplingUsage{
				TotalTokens:    12,
				CostInUsdTicks: int64Ptr(123),
			},
			Images: []*xaipb.GeneratedImage{{
				RespectModeration: true,
				Image:             &xaipb.GeneratedImage_Base64{Base64: "data:image/jpeg;base64,aGVsbG8="},
			}},
		},
	}
	s.server = grpc.NewServer()
	xaipb.RegisterImageServer(s.server, s)
	go func() {
		if err := s.server.Serve(s.listener); err != nil {
			t.Errorf("bufconn server exited: %v", err)
		}
	}()
	return s
}

func (s *imageBufconnServer) close() {
	s.server.Stop()
	_ = s.listener.Close()
}

func (s *imageBufconnServer) dialer(ctx context.Context, _ string) (net.Conn, error) {
	return s.listener.DialContext(ctx)
}

func (s *imageBufconnServer) GenerateImage(_ context.Context, req *xaipb.GenerateImageRequest) (*xaipb.ImageResponse, error) {
	s.request = req
	return s.response, nil
}
