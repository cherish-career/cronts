package rpc

import (
	"context"
	"errors"

	"github.com/BitofferHub/pkg/middlewares/discovery"
	pb "github.com/cherish-career/cronts/user/api/user/v1"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	transgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	"google.golang.org/grpc"
)

const UserSvrName = "user-svr"

func userConn(ctx context.Context) (*grpc.ClientConn, error) {
	endpoint := discovery.GetServiceDiscovery(UserSvrName).GetGrpcEndPoint()
	if endpoint == "" {
		return nil, errors.New("user service is unavailable")
	}
	return transgrpc.DialInsecure(ctx, transgrpc.WithEndpoint(endpoint),
		transgrpc.WithMiddleware(metadata.Client()))
}

func GetUserInfo(ctx context.Context, userID int64) (string, error) {
	conn, err := userConn(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	reply, err := pb.NewUserClient(conn).GetUser(ctx, &pb.GetUserRequest{UserID: userID})
	if err != nil {
		return "", err
	}
	return reply.GetData().GetUserName(), nil
}

func GetUserInfoByName(ctx context.Context, userName string) (*pb.GetUserReplyData, error) {
	conn, err := userConn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	reply, err := pb.NewUserClient(conn).GetUserByName(ctx, &pb.GetUserByNameRequest{UserName: userName})
	if err != nil {
		return nil, err
	}
	return reply.GetData(), nil
}
