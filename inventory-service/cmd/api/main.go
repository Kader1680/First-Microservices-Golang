package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/grpcserver"
	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/service"
	inventoryv1 "github.com/Kader1680/First-Microservices-Golang/inventory-service/pb/inventory/v1"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

func main() {
	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://admin:secret@localhost:5433/inventory_db?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("unable to connect to inventory_db: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("inventory_db ping failed: %v", err)
	}
	log.Println("Connected to inventory_db!")

	invSvc := service.NewInventoryService(pool)
	invHandler := handler.NewInventoryHandler(invSvc)

	mux := http.NewServeMux()
	invHandler.RegisterRoutes(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}

	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50052"
	}

	go func() {
			lis, err := net.Listen("tcp", ":"+grpcPort)
			if err != nil {
				log.Fatalf("failed to listen on gRPC port %s: %v", grpcPort, err)
			}
			grpcSrv := grpc.NewServer()
			inventoryv1.RegisterInvnetoryServiceServer(grpcSrv, grpcserver.NewServer(invSvc))
			log.Printf("Inventory gRPC server running on :%s", grpcPort)
			if err := grpcSrv.Serve(lis); err != nil {
				log.Fatalf("gRPC server failed: %v", err)
			}
	}()
		
	log.Printf("Inventory Service running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}