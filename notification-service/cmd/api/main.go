package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/service"
)

func main() {
	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://admin:secret@localhost:5433/notification_db?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("unable to connect to notification_db: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("notification_db ping failed: %v", err)
	}
	log.Println("Connected to notification_db!")

	notifySvc := service.NewNotificationService(pool)
	notifyHandler := handler.NewNotificationHandler(notifySvc)

	mux := http.NewServeMux()
	notifyHandler.RegisterRoutes(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}
	log.Printf("Notification Service running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}