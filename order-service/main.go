package main

import (
	"net/http"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/service"
	"log"
)

func main() {
	orderSrv := service.NewOrderService()
	orderHandler := handler.NewOrderHandler(orderSrv)

	serverMux :=  http.NewServeMux()

	orderHandler.RegisterRouter(serverMux)

	port := ":8080"

	log.Printf("Order Service running on http://localhost%s", port)
	if err := http.ListenAndServe(port, serverMux); err != nil {
			log.Fatal(err)
		}
	
}
