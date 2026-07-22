package ateclient

import (
	"context"
	"fmt"

	"github.com/agent-substrate/substrate/pkg/proto/ateapipb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type Client struct {
	conn  *grpc.ClientConn
	api   ateapipb.ControlClient
	token string
}

func New(_ context.Context, target, token string) (*Client, error) {
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create grpc client: %w", err)
	}
	return &Client{conn: conn, api: ateapipb.NewControlClient(conn), token: token}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) ListActors(ctx context.Context) ([]*ateapipb.Actor, error) {
	ctx = c.authContext(ctx)
	var out []*ateapipb.Actor
	pageToken := ""
	for {
		resp, err := c.api.ListActors(ctx, &ateapipb.ListActorsRequest{PageSize: 1000, PageToken: pageToken})
		if err != nil {
			return nil, fmt.Errorf("list actors: %w", err)
		}
		out = append(out, resp.GetActors()...)
		pageToken = resp.GetNextPageToken()
		if pageToken == "" {
			return out, nil
		}
	}
}

func (c *Client) ListWorkers(ctx context.Context) ([]*ateapipb.Worker, error) {
	resp, err := c.api.ListWorkers(c.authContext(ctx), &ateapipb.ListWorkersRequest{})
	if err != nil {
		return nil, fmt.Errorf("list workers: %w", err)
	}
	return resp.GetWorkers(), nil
}

func (c *Client) ResumeActor(ctx context.Context, atespace, name string) error {
	_, err := c.api.ResumeActor(c.authContext(ctx), &ateapipb.ResumeActorRequest{Actor: &ateapipb.ObjectRef{Atespace: atespace, Name: name}})
	if err != nil {
		return fmt.Errorf("resume actor %s/%s: %w", atespace, name, err)
	}
	return nil
}

func (c *Client) SuspendActor(ctx context.Context, atespace, name string) error {
	_, err := c.api.SuspendActor(c.authContext(ctx), &ateapipb.SuspendActorRequest{Actor: &ateapipb.ObjectRef{Atespace: atespace, Name: name}})
	if err != nil {
		return fmt.Errorf("suspend actor %s/%s: %w", atespace, name, err)
	}
	return nil
}

func (c *Client) authContext(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+c.token)
}
