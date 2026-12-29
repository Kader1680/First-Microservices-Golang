package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math/rand/v2"
	"net/http"

	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/events"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/model"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/service"
)

type OrderCreatedPublisher interface {
    PublishOrderCreated(context.Context, events.OrderCreatedEvent) error
}


type OrderHandler struct {
	svc *service.OrderService
	publisher OrderCreatedPublisher
}

func NewOrderHandler (svc *service.OrderService, publisher OrderCreatedPublisher) *OrderHandler{
	return &OrderHandler{svc: svc, publisher: publisher}
}

func (h *OrderHandler) RegisterRouter(mux *http.ServeMux){
	mux.HandleFunc("GET /orders", h.GetAll)
	mux.HandleFunc("POST /orders", h.Create)
	mux.HandleFunc("GET /orders/{id}", h.GetById)
	mux.HandleFunc("PATCH /orders/{id}", h.Update)
	mux.HandleFunc("DELETE /orders/{id}", h.Delete)
	
}


func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
func (h *OrderHandler) GetAll(w http.ResponseWriter, r *http.Request){
	orders, err := h.svc.GetAll(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return 
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request){
	var req model.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
			return
	}
	if req.UserID == 0 || len(req.Items) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "userId and items are required"})
			return
	}
	order, err := h.svc.Create(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if err := h.publisher.PublishOrderCreated(r.Context(), events.OrderCreatedEvent{
		ID:          rand.Int64(),
		UserID:      order.UserID,
		OrderID:     order.ID,
		TotalAmount: order.TotalAmount,
		Status:      string(order.Status),
		CreatedAt:   order.CreatedAt,
	}); err != nil {
		log.Printf("failed to publish order-created event for %s: %v", order.ID, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "order created but event publishing failed",
		})
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

func (h *OrderHandler) GetById(w http.ResponseWriter, r *http.Request){

	id := r.PathValue("id")
	
	order, err := h.svc.GetByID(r.Context(), id)
	if errors.Is(err, errors.New("order not found")) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
			return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) Delete(w http.ResponseWriter, r *http.Request){

	id := r.PathValue("id")
 
	if err := h.svc.Delete(r.Context(), id); errors.Is(err, errors.New("order not found")) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
			return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *OrderHandler) Update(w http.ResponseWriter, r *http.Request){

	id := r.PathValue("id")
	var req model.UpdatedOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}

	order, err := h.svc.UpdateStatus(r.Context(), id, req.Status)
	if errors.Is(err, errors.New("order not found")) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	writeJSON(w, http.StatusOK, order)
	
}