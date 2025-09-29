package grpccli

import (
	"context"
	"time"

	pb "msa-auth-mfa/internal/domain/proto/ruler"

	grpc "google.golang.org/grpc"
	insecure "google.golang.org/grpc/credentials/insecure"
)

func CallSayRuler(addr, AppName string, ipUser string, ipAddress string) (*pb.PolicyRuleRes, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	c := pb.NewRulerServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.PolicyRule(ctx, &pb.PolicyRuleReq{
		IpAddress: ipAddress,
		AppName:   AppName,
		UserId:    ipUser,
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}
