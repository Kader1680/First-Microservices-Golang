package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/model"
	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/service"
)
	

type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler (svc *service.NotificationService ) *NotificationHandler{
	return &NotificationHandler{svc:svc }
}


func (n *NotificationHandler) RegisterRouter(mux *http.ServeMux){

	mux.HandleFunc("GET /notifications", n.GetAll)
	mux.HandleFunc("POST /notifications", n.Create)
	mux.HandleFunc("GET /notifications/{id}", n.GetById)
	
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
	
}

func (n *NotificationHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, n.svc.GetAll())
}
func (n *NotificationHandler) Create(w http.ResponseWriter, r *http.Request)  {
	var req model.CreateNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
			return
	}
	if req.OrderID == 0	 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "order ID are required"})
			return
	}
	notification := n.svc.Create(req)
	writeJSON(w, http.StatusCreated, notification)
}



func (n *NotificationHandler) GetById(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid Notification id"})
		return
	}

	notification, err := n.svc.GetByID(id)
	if err != nil {
		if errors.Is(err, service.ErrInventoryNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "notification not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch notification"})
		return
	}

	writeJSON(w, http.StatusOK, notification)
}