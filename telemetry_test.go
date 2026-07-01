package xai

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	oteltrace "go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
)

func TestSetupTelemetryRecordsClientRPCSpanWithCustomProvider(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))

	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newAuthBufconnServer(t)
	defer server.close()

	client, err := NewClient(
		WithAPIKey("test-key"),
		WithHost(server.target),
		WithInsecure(),
		WithDialOption(grpc.WithContextDialer(server.dialer)),
	)
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	defer client.Close()

	if _, err := client.Auth.GetAPIKeyInfo(context.Background()); err != nil {
		t.Fatalf("GetAPIKeyInfo() err = %v", err)
	}

	spans := exporter.GetSpans()
	if len(spans) != 2 {
		t.Fatalf("exported spans = %d, want RPC and resource spans", len(spans))
	}
	span := findSpanByName(t, spans, "/xai_api.Auth/get_api_key_info")
	if span.SpanKind != oteltrace.SpanKindClient {
		t.Fatalf("span kind = %v, want client", span.SpanKind)
	}
	findSpanByName(t, spans, "get_api_key_info")
}

func TestAuthRecordsPythonResourceSpan(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newAuthBufconnServer(t)
	defer server.close()

	client, err := NewClient(
		WithAPIKey("test-key"),
		WithHost(server.target),
		WithInsecure(),
		WithDialOption(grpc.WithContextDialer(server.dialer)),
	)
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	defer client.Close()

	if _, err := client.Auth.GetAPIKeyInfo(context.Background()); err != nil {
		t.Fatalf("GetAPIKeyInfo() err = %v", err)
	}

	span := findSpanByName(t, exporter.GetSpans(), "get_api_key_info")
	if span.SpanKind != oteltrace.SpanKindClient {
		t.Fatalf("span kind = %v, want client", span.SpanKind)
	}
}

func TestSetupTelemetryAddsExporterOptionsToCustomProvider(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")

	var output bytes.Buffer
	provider := sdktrace.NewTracerProvider()
	shutdown, err := SetupTelemetry(
		context.Background(),
		WithTelemetryProvider(provider),
		WithConsoleExporter(&output),
	)
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}

	_, span := getTracer("test").Start(context.Background(), "custom-provider-console-test")
	span.End()
	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown() err = %v", err)
	}
	if !bytes.Contains(output.Bytes(), []byte("custom-provider-console-test")) {
		t.Fatalf("console exporter output = %q, want span name", output.String())
	}
}

func TestDisabledTracingSkipsClientRPCSpan(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "true")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))

	shutdown, err := SetupTelemetry(context.Background(), WithTelemetryProvider(provider))
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}
	defer shutdown(context.Background())

	server := newAuthBufconnServer(t)
	defer server.close()

	client, err := NewClient(
		WithAPIKey("test-key"),
		WithHost(server.target),
		WithInsecure(),
		WithDialOption(grpc.WithContextDialer(server.dialer)),
	)
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	defer client.Close()

	if _, err := client.Auth.GetAPIKeyInfo(context.Background()); err != nil {
		t.Fatalf("GetAPIKeyInfo() err = %v", err)
	}
	if spans := exporter.GetSpans(); len(spans) != 0 {
		t.Fatalf("exported spans = %d, want none when tracing is disabled", len(spans))
	}
}

func TestShouldDisableSensitiveTelemetryAttributesReadsPythonEnv(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "")
	if ShouldDisableSensitiveTelemetryAttributes() {
		t.Fatal("ShouldDisableSensitiveTelemetryAttributes() = true, want false for empty env")
	}

	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "1")
	if !ShouldDisableSensitiveTelemetryAttributes() {
		t.Fatal("ShouldDisableSensitiveTelemetryAttributes() = false, want true for 1")
	}

	t.Setenv("XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES", "TRUE")
	if !ShouldDisableSensitiveTelemetryAttributes() {
		t.Fatal("ShouldDisableSensitiveTelemetryAttributes() = false, want true for TRUE")
	}
}

func TestSetupTelemetryRejectsUnsupportedOTLPProtocol(t *testing.T) {
	_, err := SetupTelemetry(context.Background(), WithOTLPProtocol("zipkin"))
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("SetupTelemetry() err = %v, want ErrInvalidOption", err)
	}
}

func TestSetupTelemetryHTTPOTLPExporterSendsSpansWithHeaders(t *testing.T) {
	t.Setenv("XAI_SDK_DISABLE_TRACING", "")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "")

	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodPost {
			t.Errorf("OTLP method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/v1/traces" {
			t.Errorf("OTLP path = %s, want /v1/traces", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization header = %q, want bearer token", got)
		}
		if body, err := io.ReadAll(r.Body); err != nil || len(body) == 0 {
			t.Errorf("OTLP body length = %d, err = %v; want non-empty protobuf body", len(body), err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	shutdown, err := SetupTelemetry(
		context.Background(),
		WithOTLPEndpoint(server.URL+"/v1/traces"),
		WithOTLPHeaders(map[string]string{"Authorization": "Bearer test-token"}),
		WithOTLPTimeout(time.Second),
	)
	if err != nil {
		t.Fatalf("SetupTelemetry() err = %v", err)
	}

	_, span := getTracer("test").Start(context.Background(), "otlp-http-test")
	span.End()
	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown() err = %v", err)
	}
	if requests.Load() == 0 {
		t.Fatal("OTLP server received no trace export requests")
	}
}

func TestSetupTelemetryRejectsUnsupportedOTLPProtocolFromEnv(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "zipkin")

	_, err := SetupTelemetry(context.Background(), WithOTLPEndpoint("http://127.0.0.1:4318/v1/traces"))
	if !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("SetupTelemetry() err = %v, want ErrInvalidOption", err)
	}
}
