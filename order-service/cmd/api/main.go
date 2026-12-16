package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/service"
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

	orderSvc := service.NewOrderService(pool, )
	orderHandler := handler.NewOrderHandler(orderSvc)

	mux := http.NewServeMux()
	orderHandler.RegisterRouter(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}
	log.Printf("Order Service running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}