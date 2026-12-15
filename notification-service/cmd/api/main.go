package main

import (
	"log"
	"net/http"

	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/service"
)

func main() {
	inventorySrv := service.NewNotificationService()
	notificationHandler := handler.NewNotificationHandler(inventorySrv)

	serverMux :=  http.NewServeMux()

	notificationHandler.RegisterRouter(serverMux)

	port := ":8082"

	log.Printf("notification Service running on http://localhost%s", port)
	if err := http.ListenAndServe(port, serverMux); err != nil {
			log.Fatal(err)
		}
	
}
