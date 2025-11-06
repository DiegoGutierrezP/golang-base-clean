package grpccli

import (
	"context"
	"fmt"
	"time"

	"msa-auth-mfa/internal/config"
	healthpb "msa-auth-mfa/internal/domain/proto/health"
	rulerpb "msa-auth-mfa/internal/domain/proto/ruler"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const defaultTimeout = 3 * time.Second

type RuleEngineClient struct {
	addr string
	conn *grpc.ClientConn
}

// NewRuleEngineClient crea y mantiene una conexión gRPC persistente.
func NewRuleEngineClient(cfg *config.Config) (*RuleEngineClient, error) {
	addr := fmt.Sprintf("%s:%d", cfg.RulerEngine.Host, cfg.RulerEngine.Grpc)

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("error conectando a RuleEngine en %s: %w", addr, err)
	}

	return &RuleEngineClient{
		addr: addr,
		conn: conn,
	}, nil
}

// Close cierra la conexión gRPC abierta.
func (c *RuleEngineClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// CallEvaluateUser llama al método EvaluateUser del motor de reglas.
func (c *RuleEngineClient) CallEvaluateUser(
	ctx context.Context,
	system *rulerpb.System,
	payload *rulerpb.Payload,
	exceptions *rulerpb.Exceptions,
) (*rulerpb.EvaluateUserResponse, error) {

	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), defaultTimeout)
		defer cancel()
	}

	client := rulerpb.NewRulerServiceClient(c.conn)

	req := &rulerpb.EvaluateUserRequest{
		System:     system,
		Payload:    payload,
		Exceptions: exceptions,
	}

	res, err := client.EvaluateUser(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("error en EvaluateUser: %w", err)
	}

	return res, nil
}

// CallHealth llama al método Health del servicio de salud.
func (c *RuleEngineClient) CallHealth(ctx context.Context, name string) (*healthpb.HealthResponse, error) {
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), defaultTimeout)
		defer cancel()
	}

	client := healthpb.NewHealthServiceClient(c.conn)

	req := &healthpb.HealthRequest{Name: name}

	res, err := client.Health(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("error en Health: %w", err)
	}

	return res, nil
}
