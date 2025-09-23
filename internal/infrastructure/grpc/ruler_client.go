package grpccli

import (
	"context"
	"time"

	pb "msa-auth-mfa/internal/domain/proto/ruler"

	grpc "google.golang.org/grpc"
	insecure "google.golang.org/grpc/credentials/insecure"
)

func CallSayRuler(addr, usurId, accion string, params map[string]string) (*pb.ValidationResponse, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	c := pb.NewRulerServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.Validate(ctx, &pb.ValidationRequest{
		UserId:     usurId,
		Accion:     accion,
		Parameters: params,
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}
