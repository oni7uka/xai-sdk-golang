package xai

import (
	"context"
	"crypto/tls"
	"errors"
	"runtime"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
)

const Version = "0.0.0"

type Client struct {
	conn           *grpc.ClientConn
	managementConn *grpc.ClientConn
	config         clientConfig

	Auth        *AuthService
	Batch       *BatchService
	Chat        *ChatService
	Collections *CollectionsService
	Files       *FilesService
	Image       *ImageService
	Models      *ModelsService
	Tokenize    *TokenizeService
	Video       *VideoService
}

func NewClient(options ...Option) (*Client, error) {
	cfg, err := resolveConfig(options)
	if err != nil {
		return nil, err
	}

	conn, err := dial(cfg.apiHost, cfg.apiKey, cfg)
	if err != nil {
		return nil, err
	}

	var managementConn *grpc.ClientConn
	if cfg.managementAPIKey != "" {
		managementConn, err = dial(cfg.managementAPIHost, cfg.managementAPIKey, cfg)
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
	}

	client := &Client{
		conn:           conn,
		managementConn: managementConn,
		config:         cfg,
	}
	client.Auth = newAuthService(conn)
	client.Batch = &BatchService{conn: conn}
	client.Chat = newChatService(conn)
	client.Collections = &CollectionsService{conn: conn, managementConn: managementConn}
	client.Files = &FilesService{conn: conn}
	client.Image = &ImageService{conn: conn}
	client.Models = newModelsService(conn)
	client.Tokenize = newTokenizeService(conn)
	client.Video = &VideoService{conn: conn}
	return client, nil
}

func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	return errors.Join(closeConn(c.managementConn), closeConn(c.conn))
}

func closeConn(conn *grpc.ClientConn) error {
	if conn == nil {
		return nil
	}
	return conn.Close()
}

func dial(target, apiKey string, cfg clientConfig) (*grpc.ClientConn, error) {
	dialOptions := []grpc.DialOption{
		grpc.WithDefaultServiceConfig(cfg.serviceConfig),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallSendMsgSize(cfg.maxSendMessageBytes),
			grpc.MaxCallRecvMsgSize(cfg.maxReceiveMessageBytes),
		),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                30_000_000_000,
			Timeout:             10_000_000_000,
			PermitWithoutStream: true,
		}),
		grpc.WithUnaryInterceptor(unaryClientInterceptor(apiKey, cfg)),
		grpc.WithStreamInterceptor(streamClientInterceptor(apiKey, cfg)),
	}
	if cfg.insecure || strings.HasPrefix(target, "localhost:") {
		dialOptions = append(dialOptions, grpc.WithTransportCredentials(insecure.NewCredentials()))
	} else {
		dialOptions = append(dialOptions, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{})))
	}
	dialOptions = append(dialOptions, cfg.dialOptions...)
	return grpc.NewClient(target, dialOptions...)
}

func unaryClientInterceptor(apiKey string, cfg clientConfig) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req any,
		reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		ctx, cancel := withDefaultTimeout(ctx, cfg.timeout)
		defer cancel()
		ctx = withRequestMetadata(ctx, apiKey, cfg)
		ctx, span := startClientRPCSpan(ctx, method)
		err := invoker(ctx, method, req, reply, cc, opts...)
		finishClientRPCSpan(span, err)
		return err
	}
}

func streamClientInterceptor(apiKey string, cfg clientConfig) grpc.StreamClientInterceptor {
	return func(
		ctx context.Context,
		desc *grpc.StreamDesc,
		cc *grpc.ClientConn,
		method string,
		streamer grpc.Streamer,
		opts ...grpc.CallOption,
	) (grpc.ClientStream, error) {
		ctx, cancel := withDefaultTimeout(ctx, cfg.timeout)
		ctx = withRequestMetadata(ctx, apiKey, cfg)
		ctx, span := startClientRPCSpan(ctx, method)
		stream, err := streamer(ctx, desc, cc, method, opts...)
		finishClientRPCSpan(span, err)
		if err != nil {
			cancel()
			return nil, err
		}
		return &cancelingClientStream{ClientStream: stream, cancel: cancel}, nil
	}
}

type cancelingClientStream struct {
	grpc.ClientStream
	cancel         context.CancelFunc
	once           sync.Once
	closeSendMu    sync.Mutex
	closeSendCount int
}

func (s *cancelingClientStream) CloseSend() error {
	err := s.ClientStream.CloseSend()
	s.closeSendMu.Lock()
	s.closeSendCount++
	shouldCancel := s.closeSendCount > 1
	s.closeSendMu.Unlock()
	if shouldCancel {
		s.cancelOnce()
	}
	return err
}

func (s *cancelingClientStream) RecvMsg(m any) error {
	err := s.ClientStream.RecvMsg(m)
	if err != nil {
		s.cancelOnce()
	}
	return err
}

func (s *cancelingClientStream) cancelOnce() {
	if s == nil || s.cancel == nil {
		return
	}
	s.once.Do(s.cancel)
}

func withDefaultTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, timeout)
}

func withRequestMetadata(ctx context.Context, apiKey string, cfg clientConfig) context.Context {
	pairs := []string{
		"xai-sdk-version", "go/" + Version,
		"xai-sdk-language", "go/" + runtime.Version(),
		"authorization", "Bearer " + apiKey,
	}
	for _, item := range cfg.metadata {
		pairs = append(pairs, item.key, item.value)
	}
	return metadata.AppendToOutgoingContext(ctx, pairs...)
}
