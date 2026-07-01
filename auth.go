package xai

import (
	"context"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type AuthService struct {
	client xaipb.AuthClient
}

func newAuthService(conn grpc.ClientConnInterface) *AuthService {
	return &AuthService{client: xaipb.NewAuthClient(conn)}
}

func (s *AuthService) GetAPIKeyInfo(ctx context.Context) (*xaipb.ApiKey, error) {
	ctx, span := startPythonResourceSpan(ctx, "github.com/xai-org/xai-sdk-golang/auth", "get_api_key_info")
	response, err := s.client.GetApiKeyInfo(ctx, &emptypb.Empty{})
	finishPythonResourceSpan(span, err)
	return response, err
}
