package grpccli

import (
	"context"
	"time"

	pb "msa-auth-mfa/internal/domain/proto/health"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func CallHealth(addr string, name string) (*pb.HealthResponse, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := pb.NewHealthServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req := &pb.HealthRequest{
		Name: name,
	}

	res, err := client.Health(ctx, req)
	if err != nil {
		return nil, err
	}

	return res, nil
}
