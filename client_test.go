package xai

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestNewClientRequiresAPIKey(t *testing.T) {
	t.Setenv("XAI_API_KEY", "")

	client, err := NewClient(WithInsecure())
	if client != nil {
		t.Fatalf("client = %#v, want nil", client)
	}
	if !errors.Is(err, ErrAPIKeyRequired) {
		t.Fatalf("err = %v, want ErrAPIKeyRequired", err)
	}
}

func TestNewClientUsesEnvAPIKeyAndCreatesResourceClients(t *testing.T) {
	t.Setenv("XAI_API_KEY", "env-key")

	client, err := NewClient(WithInsecure())
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	defer client.Close()

	if client.Auth == nil || client.Batch == nil || client.Chat == nil || client.Collections == nil ||
		client.Files == nil || client.Image == nil || client.Models == nil || client.Tokenize == nil || client.Video == nil {
		t.Fatalf("NewClient() did not initialize every public resource client: %#v", client)
	}
	if got := client.config.apiKey; got != "env-key" {
		t.Fatalf("api key = %q, want env key", got)
	}
}

func TestNewClientUsesEnvManagementAPIKey(t *testing.T) {
	t.Setenv("XAI_API_KEY", "env-key")
	t.Setenv("XAI_MANAGEMENT_KEY", "management-key")

	client, err := NewClient(WithInsecure())
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	defer client.Close()

	if got := client.config.managementAPIKey; got != "management-key" {
		t.Fatalf("management key = %q, want env management key", got)
	}
	if client.managementConn == nil {
		t.Fatal("managementConn = nil, want optional management channel when key is configured")
	}
}

func TestNewClientUsesPythonTransportDefaults(t *testing.T) {
	client, err := NewClient(WithAPIKey("test-key"), WithInsecure())
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	defer client.Close()

	if got := client.config.apiHost; got != "api.x.ai" {
		t.Fatalf("api host = %q, want api.x.ai", got)
	}
	if got := client.config.managementAPIHost; got != "management-api.x.ai" {
		t.Fatalf("management host = %q, want management-api.x.ai", got)
	}
	if got := client.config.timeout; got != 27*time.Minute {
		t.Fatalf("timeout = %s, want 27m", got)
	}
	if got := client.config.maxSendMessageBytes; got != 20*(1<<20) {
		t.Fatalf("max send bytes = %d, want 20 MiB", got)
	}
	if got := client.config.maxReceiveMessageBytes; got != 20*(1<<20) {
		t.Fatalf("max receive bytes = %d, want 20 MiB", got)
	}
	if !strings.Contains(client.config.serviceConfig, `"maxAttempts": 5`) {
		t.Fatalf("service config %q does not contain maxAttempts 5", client.config.serviceConfig)
	}
	if !strings.Contains(client.config.serviceConfig, `"UNAVAILABLE"`) {
		t.Fatalf("service config %q does not contain UNAVAILABLE retry code", client.config.serviceConfig)
	}
}

func TestAuthRequestSendsAuthorizationMetadataAndDefaultTimeout(t *testing.T) {
	server := newAuthBufconnServer(t)
	defer server.close()

	client, err := NewClient(
		WithAPIKey("test-key"),
		WithHost(server.target),
		WithInsecure(),
		WithMetadata("x-custom", "custom-value"),
		WithDialOption(grpc.WithContextDialer(server.dialer)),
	)
	if err != nil {
		t.Fatalf("NewClient() err = %v", err)
	}
	defer client.Close()

	info, err := client.Auth.GetAPIKeyInfo(context.Background())
	if err != nil {
		t.Fatalf("GetAPIKeyInfo() err = %v", err)
	}
	if got := info.GetApiKeyId(); got != "server-key-id" {
		t.Fatalf("api key id = %q, want server-key-id", got)
	}

	if got := server.authHeader; got != "Bearer test-key" {
		t.Fatalf("authorization = %q, want Bearer test-key", got)
	}
	if got := server.customMetadata; got != "custom-value" {
		t.Fatalf("x-custom metadata = %q, want custom-value", got)
	}
	if !strings.HasPrefix(server.sdkVersion, "go/") {
		t.Fatalf("xai-sdk-version = %q, want go/<version>", server.sdkVersion)
	}
	if !strings.HasPrefix(server.sdkLanguage, "go/") {
		t.Fatalf("xai-sdk-language = %q, want go/<runtime>", server.sdkLanguage)
	}
	if !server.hadDeadline {
		t.Fatal("request context had no deadline, want default timeout")
	}
	if server.deadlineRemaining <= 26*time.Minute || server.deadlineRemaining > 27*time.Minute {
		t.Fatalf("deadline remaining = %s, want within default 27m timeout", server.deadlineRemaining)
	}
}

func TestCloseClosesAuthConnection(t *testing.T) {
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
	if err := client.Close(); err != nil {
		t.Fatalf("Close() err = %v", err)
	}

	_, err = client.Auth.GetAPIKeyInfo(context.Background())
	if err == nil {
		t.Fatal("GetAPIKeyInfo() after Close() err = nil, want closed connection error")
	}
}

type authBufconnServer struct {
	xaipb.UnimplementedAuthServer

	listener *bufconn.Listener
	server   *grpc.Server
	target   string

	authHeader        string
	customMetadata    string
	sdkVersion        string
	sdkLanguage       string
	hadDeadline       bool
	deadlineRemaining time.Duration
}

func newAuthBufconnServer(t *testing.T) *authBufconnServer {
	t.Helper()

	s := &authBufconnServer{
		listener: bufconn.Listen(1024 * 1024),
		target:   "passthrough:///xai-test-bufconn",
	}
	s.server = grpc.NewServer()
	xaipb.RegisterAuthServer(s.server, s)
	go func() {
		if err := s.server.Serve(s.listener); err != nil {
			t.Errorf("bufconn server exited: %v", err)
		}
	}()
	return s
}

func (s *authBufconnServer) close() {
	s.server.Stop()
	_ = s.listener.Close()
}

func (s *authBufconnServer) dialer(ctx context.Context, _ string) (net.Conn, error) {
	return s.listener.DialContext(ctx)
}

func (s *authBufconnServer) GetApiKeyInfo(ctx context.Context, _ *emptypb.Empty) (*xaipb.ApiKey, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	s.authHeader = firstMetadata(md, "authorization")
	s.customMetadata = firstMetadata(md, "x-custom")
	s.sdkVersion = firstMetadata(md, "xai-sdk-version")
	s.sdkLanguage = firstMetadata(md, "xai-sdk-language")
	deadline, ok := ctx.Deadline()
	s.hadDeadline = ok
	if ok {
		s.deadlineRemaining = time.Until(deadline)
	}
	return &xaipb.ApiKey{ApiKeyId: "server-key-id"}, nil
}

func firstMetadata(md metadata.MD, key string) string {
	values := md.Get(key)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}
