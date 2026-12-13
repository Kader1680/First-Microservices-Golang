package main

import (
	"net/http"
	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/handler"
	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/service"
	"log"
)

func main() {
	inventorySrv := service.NewOrderService()
	inventoryHandler := handler.NewInventoryHandler(inventorySrv)

	serverMux :=  http.NewServeMux()

	inventoryHandler.RegisterRouter(serverMux)

	port := ":8081"

	log.Printf("inventory Service running on http://localhost%s", port)
	if err := http.ListenAndServe(port, serverMux); err != nil {
			log.Fatal(err)
		}
	
}
