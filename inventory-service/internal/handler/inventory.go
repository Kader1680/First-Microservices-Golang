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

func NewInventoryHandler(svc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

func (h *InventoryHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /inventory", h.GetAll)
	mux.HandleFunc("POST /inventory", h.Create)
	mux.HandleFunc("GET /inventory/{productId}", h.GetByProductID)
	mux.HandleFunc("PATCH /inventory/{productId}", h.UpdateStock)
	mux.HandleFunc("POST /inventory/reserve", h.Reserve)
}

func (h *InventoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.GetAll(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventoryHandler) GetByProductID(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("productId"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "productId must be a valid integer"})
		return
	}

	item, err := h.svc.GetByProductID(r.Context(), productID)
	if errors.Is(err, service.ErrProductNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateInventoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}
	if req.ProductId <= 0 || req.Quantity < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "valid productId and non-negative quantity are required"})
		return
	}

	item, err := h.svc.Create(r.Context(), req)
	if errors.Is(err, service.ErrProductExists) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *InventoryHandler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("productId"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "productId must be a valid integer"})
		return
	}

	var req model.UpdateQuantityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Quantity < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "valid non-negative quantity is required"})
		return
	}

	item, err := h.svc.UpdateStock(r.Context(), productID, req.Quantity)
	if errors.Is(err, service.ErrProductNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) Reserve(w http.ResponseWriter, r *http.Request) {
	var req model.ReserveStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID <= 0 || req.Quantity <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "valid productId and positive quantity are required"})
		return
	}

	item, err := h.svc.Reserve(r.Context(), req.ProductID, req.Quantity)
	if errors.Is(err, service.ErrProductNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if errors.Is(err, service.ErrInsufficientStock) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}