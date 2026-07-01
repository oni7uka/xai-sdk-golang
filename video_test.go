package xai

import (
	"context"
	"errors"
	"math"
	"net"
	"testing"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
)

func TestVideoPrepareMapsRequestAndBatchID(t *testing.T) {
	service := &VideoService{}

	batch, err := service.Prepare(
		"make it move",
		"grok-imagine-video",
		WithVideoBatchRequestID("video-1"),
		WithVideoImageFileID("image-file-1"),
		WithVideoURL("https://example.com/input.mp4"),
		WithVideoDuration(6),
		WithVideoAspectRatio(VideoAspectRatio16x9),
		WithVideoResolution(VideoResolution720P),
		WithVideoReferenceImageFileIDs("ref-file-1", "ref-file-2"),
		WithVideoReferenceImageURLs("https://example.com/ref.png"),
		WithVideoStorageOptions(ImageStorage("out.mp4", WithStorageExpiresAfter(7200), WithPublicURL(86400))),
	)
	if err != nil {
		t.Fatalf("Prepare() err = %v", err)
	}
	if got := batch.GetBatchRequestId(); got != "video-1" {
		t.Fatalf("batch request id = %q, want video-1", got)
	}
	req := batch.GetVideoRequest()
	if req == nil {
		t.Fatal("video request is nil")
	}
	if req.GetPrompt() != "make it move" || req.GetModel() != "grok-imagine-video" {
		t.Fatalf("prompt/model = %q/%q, want request values", req.GetPrompt(), req.GetModel())
	}
	if got := req.GetImage().GetFileId(); got != "image-file-1" {
		t.Fatalf("image file id = %q, want image-file-1", got)
	}
	if req.GetImage().GetDetail() != xaipb.ImageDetail_DETAIL_AUTO {
		t.Fatalf("image detail = %v, want auto", req.GetImage().GetDetail())
	}
	if got := req.GetVideo().GetUrl(); got != "https://example.com/input.mp4" {
		t.Fatalf("video url = %q, want input URL", got)
	}
	if req.Duration == nil || req.GetDuration() != 6 {
		t.Fatalf("duration = %v, want 6", req.Duration)
	}
	if req.AspectRatio == nil || req.GetAspectRatio() != xaipb.VideoAspectRatio_VIDEO_ASPECT_RATIO_16_9 {
		t.Fatalf("aspect ratio = %v, want 16:9", req.AspectRatio)
	}
	if req.Resolution == nil || req.GetResolution() != xaipb.VideoResolution_VIDEO_RESOLUTION_720P {
		t.Fatalf("resolution = %v, want 720p", req.Resolution)
	}
	if len(req.GetReferenceImages()) != 3 {
		t.Fatalf("reference images len = %d, want 3", len(req.GetReferenceImages()))
	}
	if got := req.GetReferenceImages()[0].GetFileId(); got != "ref-file-1" {
		t.Fatalf("reference[0] file id = %q, want ref-file-1", got)
	}
	if got := req.GetReferenceImages()[1].GetFileId(); got != "ref-file-2" {
		t.Fatalf("reference[1] file id = %q, want ref-file-2", got)
	}
	if got := req.GetReferenceImages()[2].GetImageUrl(); got != "https://example.com/ref.png" {
		t.Fatalf("reference[2] url = %q, want ref URL", got)
	}
	if req.GetStorageOptions().GetFilename() != "out.mp4" {
		t.Fatalf("storage filename = %q, want out.mp4", req.GetStorageOptions().GetFilename())
	}
}

func TestVideoPrepareRejectsMutuallyExclusiveInputs(t *testing.T) {
	service := &VideoService{}

	tests := []struct {
		name    string
		options []VideoOption
	}{
		{
			name:    "image url and image file",
			options: []VideoOption{WithVideoImageURL("https://example.com/input.png"), WithVideoImageFileID("image-file-1")},
		},
		{
			name:    "video url and video file",
			options: []VideoOption{WithVideoURL("https://example.com/input.mp4"), WithVideoFileID("video-file-1")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.Prepare("prompt", "grok-imagine-video", tt.options...)
			if !errors.Is(err, ErrInvalidOption) {
				t.Fatalf("Prepare() err = %v, want ErrInvalidOption", err)
			}
		})
	}
}

func TestVideoPrepareExtensionMapsRequest(t *testing.T) {
	service := &VideoService{}

	batch, err := service.PrepareExtension(
		"continue the shot",
		"grok-imagine-video",
		WithVideoBatchRequestID("extend-1"),
		WithVideoFileID("video-file-1"),
		WithVideoDuration(4),
		WithVideoStorageOptions(ImageStorage("extended.mp4")),
	)
	if err != nil {
		t.Fatalf("PrepareExtension() err = %v", err)
	}
	if got := batch.GetBatchRequestId(); got != "extend-1" {
		t.Fatalf("batch request id = %q, want extend-1", got)
	}
	req := batch.GetVideoExtensionRequest()
	if req == nil {
		t.Fatal("video extension request is nil")
	}
	if got := req.GetVideo().GetFileId(); got != "video-file-1" {
		t.Fatalf("video file id = %q, want video-file-1", got)
	}
	if req.Duration == nil || req.GetDuration() != 4 {
		t.Fatalf("duration = %v, want 4", req.Duration)
	}
	if req.GetStorageOptions().GetFilename() != "extended.mp4" {
		t.Fatalf("storage filename = %q, want extended.mp4", req.GetStorageOptions().GetFilename())
	}
}

func TestVideoPrepareExtensionRequiresVideoInput(t *testing.T) {
	service := &VideoService{}

	_, err := service.PrepareExtension("prompt", "grok-imagine-video")
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("PrepareExtension() err = %v, want ErrInvalidOption", err)
	}
}

func TestVideoStartAndGetUseDeferredVideoRPCs(t *testing.T) {
	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{{Status: xaipb.DeferredStatus_PENDING}}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	start, err := client.Video.Start(context.Background(), "prompt", "grok-imagine-video", WithVideoDuration(5))
	if err != nil {
		t.Fatalf("Start() err = %v", err)
	}
	if start.GetRequestId() != "video-request-1" {
		t.Fatalf("start request id = %q, want video-request-1", start.GetRequestId())
	}
	if server.generateRequest == nil {
		t.Fatal("server did not receive GenerateVideo request")
	}
	if server.generateRequest.Duration == nil || server.generateRequest.GetDuration() != 5 {
		t.Fatalf("duration = %v, want 5", server.generateRequest.Duration)
	}

	status, err := client.Video.Get(context.Background(), "video-request-1")
	if err != nil {
		t.Fatalf("Get() err = %v", err)
	}
	if status.GetStatus() != xaipb.DeferredStatus_PENDING {
		t.Fatalf("status = %v, want pending", status.GetStatus())
	}
	if len(server.getRequests) != 1 || server.getRequests[0].GetRequestId() != "video-request-1" {
		t.Fatalf("get requests = %v, want request id video-request-1", server.getRequests)
	}
}

func TestVideoStartRecordsPythonGenAISpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newVideoBufconnServer(t)
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	_, err = client.Video.Start(
		context.Background(),
		"make it move",
		"grok-imagine-video",
		WithVideoDuration(6),
		WithVideoAspectRatio(VideoAspectRatio16x9),
		WithVideoResolution(VideoResolution720P),
		WithVideoStorageOptions(ImageStorage("out.mp4", WithStorageExpiresAfter(7200), WithPublicURL(86400))),
	)
	if err != nil {
		t.Fatalf("Start() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "video.start grok-imagine-video")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":                "generate_video",
		"gen_ai.request.model":                 "grok-imagine-video",
		"gen_ai.provider.name":                 "xai",
		"server.address":                       "api.x.ai",
		"gen_ai.output.type":                   "video",
		"gen_ai.prompt":                        "make it move",
		"gen_ai.request.storage":               true,
		"gen_ai.request.storage.filename":      "out.mp4",
		"gen_ai.request.storage.expires_after": int64(7200),
		"gen_ai.request.storage.public_url":    true,
		"gen_ai.request.video.duration":        int64(6),
		"gen_ai.request.video.aspect_ratio":    "16:9",
		"gen_ai.request.video.resolution":      "720p",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestVideoGeneratePollsUntilDone(t *testing.T) {
	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{
		{Status: xaipb.DeferredStatus_PENDING},
		{Status: xaipb.DeferredStatus_DONE, Response: newVideoProtoResponse("https://example.com/out.mp4", 8)},
	}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	response, err := client.Video.Generate(
		context.Background(),
		"prompt",
		"grok-imagine-video",
		WithVideoPollInterval(time.Millisecond),
		WithVideoPollTimeout(time.Second),
	)
	if err != nil {
		t.Fatalf("Generate() err = %v", err)
	}
	if len(server.getRequests) != 2 {
		t.Fatalf("get requests length = %d, want 2", len(server.getRequests))
	}
	if got, err := response.URL(); err != nil || got != "https://example.com/out.mp4" {
		t.Fatalf("URL() = %q, %v; want output URL", got, err)
	}
	if response.Duration() != 8 {
		t.Fatalf("duration = %d, want 8", response.Duration())
	}
	if cost := response.CostUSD(); cost == nil || math.Abs(*cost-0.0000000456) > 1e-18 {
		t.Fatalf("cost = %v, want 0.0000000456", cost)
	}
}

func TestVideoGenerateRecordsPythonGenAISpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{{
		Status:   xaipb.DeferredStatus_DONE,
		Response: newTelemetryVideoProtoResponse("https://example.com/out.mp4", 8),
	}}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	_, err = client.Video.Generate(
		context.Background(),
		"generate video",
		"grok-imagine-video",
		WithVideoDuration(8),
		WithVideoAspectRatio(VideoAspectRatio9x16),
		WithVideoResolution(VideoResolution480P),
		WithVideoPollInterval(time.Millisecond),
	)
	if err != nil {
		t.Fatalf("Generate() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "video.generate grok-imagine-video")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":                      "generate_video",
		"gen_ai.prompt":                              "generate video",
		"gen_ai.request.video.duration":              int64(8),
		"gen_ai.request.video.aspect_ratio":          "9:16",
		"gen_ai.request.video.resolution":            "480p",
		"gen_ai.response.model":                      "grok-imagine-video",
		"gen_ai.usage.input_tokens":                  int64(5),
		"gen_ai.usage.output_tokens":                 int64(7),
		"gen_ai.usage.total_tokens":                  int64(12),
		"gen_ai.usage.reasoning_tokens":              int64(1),
		"gen_ai.usage.cached_prompt_text_tokens":     int64(2),
		"gen_ai.usage.prompt_text_tokens":            int64(3),
		"gen_ai.usage.prompt_image_tokens":           int64(4),
		"gen_ai.usage.cost_in_usd_ticks":             int64(1234),
		"gen_ai.response.0.video.respect_moderation": true,
		"gen_ai.response.0.video.url":                "https://example.com/out.mp4",
		"gen_ai.response.0.video.duration":           int64(8),
		"gen_ai.response.0.video.file_id":            "video-file-1",
		"gen_ai.response.0.video.public_url":         "https://public.example.com/out.mp4",
		"gen_ai.response.0.video.public_url_error":   "public warning",
		"gen_ai.response.0.video.storage_error":      "storage warning",
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestVideoGenerateOmitsSensitiveSpanAttributesWhenDisabled(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "true")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{{
		Status:   xaipb.DeferredStatus_DONE,
		Response: newTelemetryVideoProtoResponse("https://example.com/out.mp4", 8),
	}}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	_, err = client.Video.Generate(
		context.Background(),
		"secret video prompt",
		"grok-imagine-video",
		WithVideoPollInterval(time.Millisecond),
	)
	if err != nil {
		t.Fatalf("Generate() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "video.generate grok-imagine-video")
	attrs := spanAttributes(span)
	if _, ok := attrs["gen_ai.prompt"]; ok {
		t.Fatalf("sensitive prompt attribute present: %v", attrs["gen_ai.prompt"])
	}
	if _, ok := attrs["gen_ai.response.0.video.url"]; ok {
		t.Fatalf("sensitive video URL attribute present: %v", attrs["gen_ai.response.0.video.url"])
	}
	if got := attrs["gen_ai.response.model"]; got != "grok-imagine-video" {
		t.Fatalf("non-sensitive response model attribute = %#v, want model", got)
	}
}

func TestVideoGenerateExpiredReturnsPollingExpired(t *testing.T) {
	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{{Status: xaipb.DeferredStatus_EXPIRED}}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	_, err := client.Video.Generate(context.Background(), "prompt", "grok-imagine-video", WithVideoPollInterval(time.Millisecond))
	if !errors.Is(err, ErrPollingExpired) {
		t.Fatalf("Generate() err = %v, want ErrPollingExpired", err)
	}
}

func TestVideoGenerateFailedReturnsVideoGenerationError(t *testing.T) {
	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{{
		Status: xaipb.DeferredStatus_FAILED,
		Response: &xaipb.VideoResponse{
			Error: &xaipb.VideoError{Code: "moderation_failed", Message: "blocked"},
		},
	}}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	_, err := client.Video.Generate(context.Background(), "prompt", "grok-imagine-video", WithVideoPollInterval(time.Millisecond))
	if !errors.Is(err, ErrVideoGenerationFailed) {
		t.Fatalf("Generate() err = %v, want ErrVideoGenerationFailed", err)
	}
	var videoErr *VideoGenerationError
	if !errors.As(err, &videoErr) {
		t.Fatalf("Generate() err = %T, want *VideoGenerationError", err)
	}
	if videoErr.Code != "moderation_failed" || videoErr.Message != "blocked" {
		t.Fatalf("video error = %#v, want moderation_failed/blocked", videoErr)
	}
}

func TestVideoGenerateIgnoresUnknownStatusUntilDone(t *testing.T) {
	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{
		{Status: xaipb.DeferredStatus_INVALID_DEFERRED_STATUS},
		{Status: xaipb.DeferredStatus_DONE, Response: newVideoProtoResponse("https://example.com/out.mp4", 8)},
	}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	response, err := client.Video.Generate(
		context.Background(),
		"prompt",
		"grok-imagine-video",
		WithVideoPollInterval(time.Millisecond),
		WithVideoPollTimeout(time.Second),
	)
	if err != nil {
		t.Fatalf("Generate() err = %v", err)
	}
	if len(server.getRequests) != 2 {
		t.Fatalf("get requests length = %d, want 2", len(server.getRequests))
	}
	if got, err := response.URL(); err != nil || got != "https://example.com/out.mp4" {
		t.Fatalf("URL() = %q, %v; want output URL", got, err)
	}
}

func TestVideoGenerateRespectsContextCancellationWhilePolling(t *testing.T) {
	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{{Status: xaipb.DeferredStatus_PENDING}}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	ctx, cancel := context.WithCancel(context.Background())
	server.onGet = func() {
		go func() {
			time.Sleep(time.Millisecond)
			cancel()
		}()
	}

	_, err := client.Video.Generate(
		ctx,
		"prompt",
		"grok-imagine-video",
		WithVideoPollInterval(time.Hour),
		WithVideoPollTimeout(time.Hour),
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Generate() err = %v, want context.Canceled", err)
	}
}

func TestVideoExtendPollsUntilDone(t *testing.T) {
	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{
		{Status: xaipb.DeferredStatus_PENDING},
		{Status: xaipb.DeferredStatus_DONE, Response: newVideoProtoResponse("https://example.com/extended.mp4", 12)},
	}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	response, err := client.Video.Extend(
		context.Background(),
		"continue",
		"grok-imagine-video",
		WithVideoURL("https://example.com/input.mp4"),
		WithVideoDuration(4),
		WithVideoPollInterval(time.Millisecond),
		WithVideoPollTimeout(time.Second),
	)
	if err != nil {
		t.Fatalf("Extend() err = %v", err)
	}
	if server.extendRequest == nil {
		t.Fatal("server did not receive ExtendVideo request")
	}
	if got := server.extendRequest.GetVideo().GetUrl(); got != "https://example.com/input.mp4" {
		t.Fatalf("extend video url = %q, want input URL", got)
	}
	if got, err := response.URL(); err != nil || got != "https://example.com/extended.mp4" {
		t.Fatalf("URL() = %q, %v; want extended URL", got, err)
	}
}

func TestVideoExtendStartRecordsPythonGenAISpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newVideoBufconnServer(t)
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	_, err = client.Video.ExtendStart(
		context.Background(),
		"continue",
		"grok-imagine-video",
		WithVideoURL("https://example.com/input.mp4"),
		WithVideoDuration(4),
		WithVideoStorageOptions(ImageStorage("extended.mp4", WithStorageExpiresAfter(3600), WithPublicURL())),
	)
	if err != nil {
		t.Fatalf("ExtendStart() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "video.extend_start grok-imagine-video")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":                "extend_video",
		"gen_ai.request.model":                 "grok-imagine-video",
		"gen_ai.provider.name":                 "xai",
		"server.address":                       "api.x.ai",
		"gen_ai.output.type":                   "video",
		"gen_ai.prompt":                        "continue",
		"gen_ai.request.storage":               true,
		"gen_ai.request.storage.filename":      "extended.mp4",
		"gen_ai.request.storage.expires_after": int64(3600),
		"gen_ai.request.storage.public_url":    true,
		"gen_ai.request.video.duration":        int64(4),
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func TestVideoExtendRecordsPythonGenAISpanAttributes(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newVideoBufconnServer(t)
	server.deferred = []*xaipb.GetDeferredVideoResponse{{
		Status:   xaipb.DeferredStatus_DONE,
		Response: newTelemetryVideoProtoResponse("https://example.com/extended.mp4", 12),
	}}
	defer server.close()

	client := newVideoTestClient(t, server)
	defer client.Close()

	_, err = client.Video.Extend(
		context.Background(),
		"continue",
		"grok-imagine-video",
		WithVideoURL("https://example.com/input.mp4"),
		WithVideoDuration(4),
		WithVideoPollInterval(time.Millisecond),
	)
	if err != nil {
		t.Fatalf("Extend() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "video.extend grok-imagine-video")
	attrs := spanAttributes(span)
	for key, want := range map[string]any{
		"gen_ai.operation.name":                      "extend_video",
		"gen_ai.prompt":                              "continue",
		"gen_ai.request.video.duration":              int64(4),
		"gen_ai.response.model":                      "grok-imagine-video",
		"gen_ai.response.0.video.url":                "https://example.com/extended.mp4",
		"gen_ai.response.0.video.duration":           int64(12),
		"gen_ai.response.0.video.respect_moderation": true,
	} {
		if got := attrs[key]; got != want {
			t.Fatalf("attribute %s = %#v, want %#v", key, got, want)
		}
	}
}

func newVideoTestClient(t *testing.T, server *videoBufconnServer) *Client {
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

type videoBufconnServer struct {
	xaipb.UnimplementedVideoServer

	listener *bufconn.Listener
	server   *grpc.Server
	target   string

	generateRequest *xaipb.GenerateVideoRequest
	extendRequest   *xaipb.ExtendVideoRequest
	getRequests     []*xaipb.GetDeferredVideoRequest
	deferred        []*xaipb.GetDeferredVideoResponse
	onGet           func()
}

func newVideoBufconnServer(t *testing.T) *videoBufconnServer {
	t.Helper()
	s := &videoBufconnServer{
		listener: bufconn.Listen(1024 * 1024),
		target:   "passthrough:///xai-video-test",
		deferred: []*xaipb.GetDeferredVideoResponse{
			{Status: xaipb.DeferredStatus_DONE, Response: newVideoProtoResponse("https://example.com/out.mp4", 8)},
		},
	}
	s.server = grpc.NewServer()
	xaipb.RegisterVideoServer(s.server, s)
	go func() {
		if err := s.server.Serve(s.listener); err != nil {
			t.Errorf("bufconn server exited: %v", err)
		}
	}()
	return s
}

func (s *videoBufconnServer) close() {
	s.server.Stop()
	_ = s.listener.Close()
}

func (s *videoBufconnServer) dialer(ctx context.Context, _ string) (net.Conn, error) {
	return s.listener.DialContext(ctx)
}

func (s *videoBufconnServer) GenerateVideo(_ context.Context, req *xaipb.GenerateVideoRequest) (*xaipb.StartDeferredResponse, error) {
	s.generateRequest = req
	return &xaipb.StartDeferredResponse{RequestId: "video-request-1"}, nil
}

func (s *videoBufconnServer) ExtendVideo(_ context.Context, req *xaipb.ExtendVideoRequest) (*xaipb.StartDeferredResponse, error) {
	s.extendRequest = req
	return &xaipb.StartDeferredResponse{RequestId: "video-request-1"}, nil
}

func (s *videoBufconnServer) GetDeferredVideo(_ context.Context, req *xaipb.GetDeferredVideoRequest) (*xaipb.GetDeferredVideoResponse, error) {
	s.getRequests = append(s.getRequests, req)
	if s.onGet != nil {
		s.onGet()
	}
	if len(s.deferred) == 0 {
		return &xaipb.GetDeferredVideoResponse{Status: xaipb.DeferredStatus_PENDING}, nil
	}
	response := s.deferred[0]
	s.deferred = s.deferred[1:]
	return response, nil
}

func newVideoProtoResponse(url string, duration int32) *xaipb.VideoResponse {
	return &xaipb.VideoResponse{
		Model: "grok-imagine-video",
		Usage: &xaipb.SamplingUsage{
			TotalTokens:    16,
			CostInUsdTicks: int64Ptr(456),
		},
		Video: &xaipb.GeneratedVideo{
			Url:               url,
			Duration:          duration,
			RespectModeration: true,
		},
	}
}

func newTelemetryVideoProtoResponse(url string, duration int32) *xaipb.VideoResponse {
	return &xaipb.VideoResponse{
		Model: "grok-imagine-video",
		Usage: &xaipb.SamplingUsage{
			PromptTokens:           5,
			CompletionTokens:       7,
			TotalTokens:            12,
			ReasoningTokens:        1,
			CachedPromptTextTokens: 2,
			PromptTextTokens:       3,
			PromptImageTokens:      4,
			CostInUsdTicks:         int64Ptr(1234),
		},
		Video: &xaipb.GeneratedVideo{
			Url:               url,
			Duration:          duration,
			RespectModeration: true,
			FileOutput: &xaipb.FileOutput{
				FileId:         "video-file-1",
				PublicUrl:      stringPtr("https://public.example.com/out.mp4"),
				PublicUrlError: stringPtr("public warning"),
			},
			StorageError: stringPtr("storage warning"),
		},
	}
}
