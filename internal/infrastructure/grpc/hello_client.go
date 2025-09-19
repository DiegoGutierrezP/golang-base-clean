package grpccli

import (
	"context"
	"time"

	pb "msa-auth-mfa/internal/domain/proto/hello"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func CallSayHello(addr, name string) (string, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return "", err
	}
	defer conn.Close()

	c := pb.NewHelloServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.SayHello(ctx, &pb.HelloRequest{Name: name})
	if err != nil {
		return "", err
	}

	return res.Message, nil
}
