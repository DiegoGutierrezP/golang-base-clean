package grpccli

import (
	"context"
	"time"

	pb "msa-auth-mfa/internal/domain/proto/ruler"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func CallEvaluateUser(addr string, system *pb.System, payload *pb.Payload, exceptions *pb.Exceptions) (*pb.EvaluateUserResponse, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := pb.NewRulerServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req := &pb.EvaluateUserRequest{
		System:     system,
		Payload:    payload,
		Exceptions: exceptions,
	}

	res, err := client.EvaluateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return res, nil
}
