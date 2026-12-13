package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/model"
	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/service"
)
type InventoryHandler struct {
	svc *service.InventoryService
}

func NewInventoryHandler (svc *service.InventoryService) *InventoryHandler{
	return &InventoryHandler{svc: svc}
}

func (h *InventoryHandler) RegisterRouter(mux *http.ServeMux){
	mux.HandleFunc("GET /inventory", h.GetAll)
	mux.HandleFunc("POST /inventory", h.Create)
	mux.HandleFunc("GET /inventory/{id}", h.GetById)
	mux.HandleFunc("PATCH /inventory/{id}", h.UpdateQuantity)
	mux.HandleFunc("DELETE /inventory/{id}", h.Delete)
	mux.HandleFunc("POST /inventory/reserve", h.Reserve)
	
}


func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
func (h *InventoryHandler) GetAll(w http.ResponseWriter, r *http.Request){
	
	writeJSON(w, http.StatusOK, h.svc.GetAll())
}

func (h *InventoryHandler) Create(w http.ResponseWriter, r *http.Request){
	var req model.CreateInventoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
			return
	}
	if req.ProductId == 0	 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "product ID are required"})
			return
	}
	inventory := h.svc.Create(req)
	writeJSON(w, http.StatusCreated, inventory)
}

func (h *InventoryHandler) GetById(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid inventory id"})
		return
	}

	inventory, err := h.svc.GetByID(id)
	if err != nil {
		if errors.Is(err, service.ErrInventoryNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "inventory not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch inventory"})
		return
	}

	writeJSON(w, http.StatusOK, inventory)
}
func (h *InventoryHandler) Delete(w http.ResponseWriter, r *http.Request){

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid inventory id"})
		return
	}
	
	if err := h.svc.Delete(id); errors.Is(err, errors.New("inventory not found")) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "inventory not found"})
			return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *InventoryHandler) UpdateQuantity(w http.ResponseWriter, r *http.Request){

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	var req model.UpdateQuantityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}

	inventory, err := h.svc.UpdateQuantity(id, req.Quantity)
	if errors.Is(err, errors.New("inventory not found")) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "inventory not found"})
		return
	}
	writeJSON(w, http.StatusOK, inventory)
	
}


func (h *InventoryHandler) Reserve(w http.ResponseWriter, r *http.Request) {
	var req model.ReserveStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID == 0 || req.Quantity <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "productId and positive quantity are required"})
		return
	}

	item, err := h.svc.Reserve(req.ProductID, req.Quantity)
	if errors.Is(err, errors.New("product not found")) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if errors.Is(err, errors.New("Insufficient Stock")) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, item)
}