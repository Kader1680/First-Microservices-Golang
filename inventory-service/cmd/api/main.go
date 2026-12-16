package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/service"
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
	log.Printf("Inventory Service running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}