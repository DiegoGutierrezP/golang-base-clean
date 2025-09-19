package grpccli

import (
	"context"
	"time"

	pb "msa-auth-mfa/internal/domain/proto/timeapi"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func CallGetTime(addr string) (string, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return "", err
	}
	defer conn.Close()

	c := pb.NewTimeServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.GetTime(ctx, &pb.TimeRequest{})
	if err != nil {
		return "", err
	}

	return res.Now, nil
}
