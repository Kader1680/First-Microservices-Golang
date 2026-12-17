// create logic for 2 functions that was declared in proto file
package grpcserver

import (
	"context"
	"errors"

	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/service"
	inventoryv1 "github.com/Kader1680/First-Microservices-Golang/inventory-service/pb/inventory/v1"
	// "google.golang.org/genproto/googleapis/rpc/status"
	// "google.golang.org/grpc/codes"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	inventoryv1.UnimplementedInvnetoryServiceServer
	svc *service.InventoryService
}

func NewServer(svc *service.InventoryService) *Server{
	return &Server{ svc : svc}
}

func (s *Server) ReserveStock(ctx context.Context, req *inventoryv1.ReserveStockRequest) (*inventoryv1.ReserveStockResponse, error) {
	if req.GetProductId() <= 0 || req.GetQuantity() <= 0 {
			return nil, status.Error(codes.InvalidArgument, "product_id and quantity must be positive")
	}

	
	item, err  := s.svc.Reserve(ctx, req.ProductId, int(req.ProductId))

	if errors.Is(err, service.ErrProductNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		if errors.Is(err, service.ErrInsufficientStock) {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to reserve stock: %v", err)		
		}

	return &inventoryv1.ReserveStockResponse{
         Reserved : true,
	     ProductId : item.ProductID,
	     Quantity : int32(item.Quantity),
	     ReservedTotal : int32(item.Reserved),
	     Message:       "stock reserved",
	}, nil

	
}

func (s *Server) ReleaseStock(ctx context.Context, req *inventoryv1.ReleaseStockRequest) (*inventoryv1.ReleaseStockResponse, error) {
	if req.GetProductId() <= 0 || req.GetQuantity() <= 0 {
			return nil, status.Error(codes.InvalidArgument, "product_id and quantity must be positive")
	}
	_, err := s.svc.UpdateStock(ctx, req.ProductId, int(req.Quantity))
	
	if errors.Is(err, service.ErrProductNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		if errors.Is(err, service.ErrInsufficientStock) {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to reserve stock: %v", err)
		}

	return &inventoryv1.ReleaseStockResponse{
		Released: true,
		Message: "Product Released",
	}, nil
	
	
}