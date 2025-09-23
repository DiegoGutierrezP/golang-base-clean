package grpccli

import (
	"context"
	"time"

	pb "msa-auth-mfa/internal/domain/proto/ruler"

	grpc "google.golang.org/grpc"
	insecure "google.golang.org/grpc/credentials/insecure"
)

func CallSayRuler(addr, usuarioId, accion string, params map[string]string) (*pb.ValidacionResponse, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	c := pb.NewReglaServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.Validar(ctx, &pb.ValidacionRequest{
		UsuarioId:  usuarioId,
		Accion:     accion,
		Parametros: params,
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}
