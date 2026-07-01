package xai

import (
	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"google.golang.org/grpc"
)

type BatchService struct {
	conn grpc.ClientConnInterface
}

type ChatService struct {
	client xaipb.ChatClient
}

type CollectionsService struct {
	conn           grpc.ClientConnInterface
	managementConn grpc.ClientConnInterface
}

type FilesService struct {
	conn grpc.ClientConnInterface
}

type ImageService struct {
	conn grpc.ClientConnInterface
}

type ModelsService struct {
	client xaipb.ModelsClient
}

type TokenizeService struct {
	client xaipb.TokenizeClient
}

type VideoService struct {
	conn grpc.ClientConnInterface
}

func newChatService(conn grpc.ClientConnInterface) *ChatService {
	return &ChatService{client: xaipb.NewChatClient(conn)}
}
