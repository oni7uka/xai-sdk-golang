package xai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

const (
	envDisableTracing             = "XAI_SDK_DISABLE_TRACING"
	envDisableSensitiveAttributes = "XAI_SDK_DISABLE_SENSITIVE_TELEMETRY_ATTRIBUTES"
	envOTLPProtocol               = "OTEL_EXPORTER_OTLP_PROTOCOL"
	defaultOTLPProtocol           = "http/protobuf"
)

var (
	telemetryMu       sync.RWMutex
	telemetryProvider oteltrace.TracerProvider
)

type TelemetryOption func(*telemetryConfig) error

type telemetryConfig struct {
	provider   *sdktrace.TracerProvider
	processors []sdktrace.SpanProcessor
	otlp       *otlpConfig
}

type otlpConfig struct {
	protocol string
	endpoint string
	headers  map[string]string
	timeout  time.Duration
}

func SetupTelemetry(ctx context.Context, options ...TelemetryOption) (func(context.Context) error, error) {
	cfg := telemetryConfig{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.otlp != nil {
		processor, err := cfg.otlp.spanProcessor(ctx)
		if err != nil {
			return nil, err
		}
		cfg.processors = append(cfg.processors, processor)
	}

	provider := cfg.provider
	if provider == nil {
		options := []sdktrace.TracerProviderOption{}
		for _, processor := range cfg.processors {
			options = append(options, sdktrace.WithSpanProcessor(processor))
		}
		resource, err := resource.New(ctx,
			resource.WithAttributes(
				attribute.String("service.name", "xai-sdk"),
				attribute.String("service.version", Version),
			),
		)
		if err != nil {
			return nil, fmt.Errorf("xai: setup telemetry resource: %w", err)
		}
		provider = sdktrace.NewTracerProvider(append(options, sdktrace.WithResource(resource))...)
		otel.SetTracerProvider(provider)
	} else {
		for _, processor := range cfg.processors {
			provider.RegisterSpanProcessor(processor)
		}
	}

	telemetryMu.Lock()
	telemetryProvider = provider
	telemetryMu.Unlock()

	return func(ctx context.Context) error {
		telemetryMu.Lock()
		if telemetryProvider == provider {
			telemetryProvider = nil
		}
		telemetryMu.Unlock()
		return provider.Shutdown(ctx)
	}, nil
}

func WithTelemetryProvider(provider *sdktrace.TracerProvider) TelemetryOption {
	return func(cfg *telemetryConfig) error {
		if provider == nil {
			return fmt.Errorf("%w: nil telemetry provider", ErrInvalidOption)
		}
		cfg.provider = provider
		return nil
	}
}

func WithConsoleExporter(writer io.Writer) TelemetryOption {
	return func(cfg *telemetryConfig) error {
		if writer == nil {
			writer = os.Stdout
		}
		cfg.processors = append(cfg.processors, sdktrace.NewSimpleSpanProcessor(consoleSpanExporter{writer: writer}))
		return nil
	}
}

func WithOTLPProtocol(protocol string) TelemetryOption {
	return func(cfg *telemetryConfig) error {
		normalized, err := normalizeOTLPProtocol(protocol)
		if err != nil {
			return err
		}
		cfg.ensureOTLP().protocol = normalized
		return nil
	}
}

func WithOTLPEndpoint(endpoint string) TelemetryOption {
	return func(cfg *telemetryConfig) error {
		cfg.ensureOTLP().endpoint = endpoint
		return nil
	}
}

func WithOTLPHeaders(headers map[string]string) TelemetryOption {
	return func(cfg *telemetryConfig) error {
		if len(headers) == 0 {
			return nil
		}
		copied := make(map[string]string, len(headers))
		for key, value := range headers {
			copied[key] = value
		}
		cfg.ensureOTLP().headers = copied
		return nil
	}
}

func WithOTLPTimeout(timeout time.Duration) TelemetryOption {
	return func(cfg *telemetryConfig) error {
		if timeout <= 0 {
			return fmt.Errorf("%w: OTLP timeout must be positive", ErrInvalidOption)
		}
		cfg.ensureOTLP().timeout = timeout
		return nil
	}
}

func (cfg *telemetryConfig) ensureOTLP() *otlpConfig {
	if cfg.otlp == nil {
		cfg.otlp = &otlpConfig{}
	}
	return cfg.otlp
}

func (cfg otlpConfig) spanProcessor(ctx context.Context) (sdktrace.SpanProcessor, error) {
	protocol := cfg.protocol
	if protocol == "" {
		var err error
		protocol, err = normalizeOTLPProtocol(os.Getenv(envOTLPProtocol))
		if err != nil {
			return nil, err
		}
		if protocol == "" {
			protocol = defaultOTLPProtocol
		}
	}

	switch protocol {
	case "grpc":
		options := []otlptracegrpc.Option{}
		if cfg.endpoint != "" {
			options = append(options, otlptracegrpc.WithEndpointURL(cfg.endpoint))
		}
		if len(cfg.headers) > 0 {
			options = append(options, otlptracegrpc.WithHeaders(cfg.headers))
		}
		if cfg.timeout > 0 {
			options = append(options, otlptracegrpc.WithTimeout(cfg.timeout))
		}
		exporter, err := otlptracegrpc.New(ctx, options...)
		if err != nil {
			return nil, fmt.Errorf("xai: setup OTLP gRPC exporter: %w", err)
		}
		return sdktrace.NewBatchSpanProcessor(exporter), nil
	case defaultOTLPProtocol:
		options := []otlptracehttp.Option{}
		if cfg.endpoint != "" {
			options = append(options, otlptracehttp.WithEndpointURL(cfg.endpoint))
		}
		if len(cfg.headers) > 0 {
			options = append(options, otlptracehttp.WithHeaders(cfg.headers))
		}
		if cfg.timeout > 0 {
			options = append(options, otlptracehttp.WithTimeout(cfg.timeout))
		}
		exporter, err := otlptracehttp.New(ctx, options...)
		if err != nil {
			return nil, fmt.Errorf("xai: setup OTLP HTTP exporter: %w", err)
		}
		return sdktrace.NewBatchSpanProcessor(exporter), nil
	default:
		return nil, fmt.Errorf("%w: unsupported OTLP protocol %q; valid options are grpc and http/protobuf", ErrInvalidOption, protocol)
	}
}

func normalizeOTLPProtocol(protocol string) (string, error) {
	normalized := strings.ToLower(protocol)
	switch normalized {
	case "", "grpc", defaultOTLPProtocol:
		return normalized, nil
	default:
		return "", fmt.Errorf("%w: unsupported OTLP protocol %q; valid options are grpc and http/protobuf", ErrInvalidOption, protocol)
	}
}

func ShouldDisableSensitiveTelemetryAttributes() bool {
	return envBool(envDisableSensitiveAttributes)
}

func getTracer(name string) oteltrace.Tracer {
	if envBool(envDisableTracing) {
		return noop.NewTracerProvider().Tracer(name)
	}
	telemetryMu.RLock()
	provider := telemetryProvider
	telemetryMu.RUnlock()
	if provider != nil {
		return provider.Tracer(name)
	}
	return otel.Tracer(name)
}

func startClientRPCSpan(ctx context.Context, method string) (context.Context, oteltrace.Span) {
	service, rpc := splitGRPCMethod(method)
	return getTracer("github.com/xai-org/xai-sdk-golang").Start(ctx, method,
		oteltrace.WithSpanKind(oteltrace.SpanKindClient),
		oteltrace.WithAttributes(
			attribute.String("rpc.system", "grpc"),
			attribute.String("rpc.service", service),
			attribute.String("rpc.method", rpc),
		),
	)
}

func finishClientRPCSpan(span oteltrace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

func splitGRPCMethod(method string) (string, string) {
	method = strings.TrimPrefix(method, "/")
	service, rpc, ok := strings.Cut(method, "/")
	if !ok {
		return method, ""
	}
	return service, rpc
}

type consoleSpanExporter struct {
	writer io.Writer
}

func (e consoleSpanExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	encoder := json.NewEncoder(e.writer)
	for _, span := range spans {
		if err := encoder.Encode(map[string]any{
			"name":       span.Name(),
			"span_kind":  span.SpanKind().String(),
			"start_time": span.StartTime(),
			"end_time":   span.EndTime(),
			"attributes": span.Attributes(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e consoleSpanExporter) Shutdown(context.Context) error {
	return nil
}

func envBool(name string) bool {
	switch strings.ToLower(os.Getenv(name)) {
	case "1", "true":
		return true
	default:
		return false
	}
}
