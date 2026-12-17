package client

import (
	"context"
	"errors"
	"time"

	inventoryv1 "github.com/Kader1680/First-Microservices-Golang/inventory-service/pb/inventory/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type InventoryClient struct {
	conn   *grpc.ClientConn
	client inventoryv1.InvnetoryServiceClient
}

func NewInventoryClient(target string) (*InventoryClient, error) {
	if target == "" {
		return nil, errors.New("inventory gRPC target address is empty")
	}

	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &InventoryClient{
		conn:   conn,
		client: inventoryv1.NewInvnetoryServiceClient(conn),
	}, nil
}

func (c *InventoryClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *InventoryClient) ReserveStock(ctx context.Context, productID int64, quantity int64) error {
	if c == nil || c.client == nil {
		return errors.New("inventory gRPC client is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := c.client.ReserveStock(callCtx, &inventoryv1.ReserveStockRequest{
		ProductId: productID,
		Quantity:  quantity,
	})
	return err
}

func (c *InventoryClient) ReleaseStock(ctx context.Context, productID int64, quantity int64) error {
	if c == nil || c.client == nil {
		return errors.New("inventory gRPC client is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := c.client.ReleaseStock(callCtx, &inventoryv1.ReleaseStockRequest{
		ProductId: productID,
		Quantity:  quantity,
	})
	return err
}