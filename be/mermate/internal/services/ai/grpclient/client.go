package grpclient

import (
	stdctx "context"
	"time"

	"mermate/internal/lib/context"
	"mermate/internal/services/ai/grpclient/ai_client"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type Client struct {
	conn   *grpc.ClientConn
	client ai_client.DiagramGeneratorClient
}

func NewClient(serverAddr string) (*Client, error) {
	ctx, cancel := stdctx.WithTimeout(stdctx.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(
		ctx,
		serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, err
	}

	client := ai_client.NewDiagramGeneratorClient(conn)
	return &Client{
		conn:   conn,
		client: client,
	}, nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) ProcessPrompt(ctx context.Context, prompt string) (description string, mermaidDiagram string, err error) {
	req := &ai_client.PromptRequest{
		Prompt: prompt,
	}

	md := metadata.New(map[string]string{
		"x-request-id": ctx.GetRequestId(),
		"x-user-id":    ctx.GetUserId(),
	})

	resp, err := c.client.ProcessPrompt(metadata.NewOutgoingContext(ctx, md), req)
	if err != nil {
		return "", "", err
	}

	return resp.GetDescription(), resp.GetMermaidDiagram(), nil
}
