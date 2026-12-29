package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/client"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/events"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://admin:secret@localhost:5433/order_db?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("unable to connect to order_db: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("order_db ping failed: %v", err)
	}
	log.Println("Connected to order_db!")

	grpcAddr := os.Getenv("INVENTORY_GRPC_ADDR")
	if grpcAddr == "" {
		grpcAddr = "localhost:50052" // Must match Inventory Service's gRPC port
	}

	invClient, err := client.NewInventoryClient(grpcAddr)
	if err != nil {
		log.Fatalf("failed to create inventory gRPC client (%s): %v", grpcAddr, err)
	}
	defer invClient.Close()
	log.Printf("Inventory gRPC client configured for %s", grpcAddr)

	orderSvc := service.NewOrderService(pool, invClient)

	
	amqpURL := os.Getenv("RABBITMQ_URL")
	if amqpURL == "" {
		amqpURL = "amqp://dev:secret123@localhost:5672/"
	}
	publisher, err := events.NewPublisher(amqpURL)
	if err != nil {
		log.Fatalf("failed to connect RabbitMQ publisher: %v", err)
	}
	defer publisher.Close()
	log.Println("Connected to RabbitMQ publisher!")

 
	orderHandler := handler.NewOrderHandler(orderSvc, publisher)

	mux := http.NewServeMux()
	orderHandler.RegisterRouter(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}



		 

	
	log.Printf("Order Service running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}