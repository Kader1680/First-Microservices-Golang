package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/events"
	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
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

	amqpURL := os.Getenv("RABBITMQ_URL")
	if amqpURL == "" {
		amqpURL = "amqp://dev:secret123@localhost:5672/"
	}
	if err := events.StartOrderCreatedConsumer(ctx, amqpURL, pool); err != nil {
		log.Fatalf("failed to start RabbitMQ consumer: %v", err)
	}
	log.Println("RabbitMQ consumer started for notifications.order.created")
	
	log.Printf("Notification Service running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

