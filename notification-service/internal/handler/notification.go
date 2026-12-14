package handler

import "github.com/Kader1680/First-Microservices-Golang/notification-service/internal/service"

type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler (svc *service.NotificationService ) *NotificationHandler{
	return &NotificationHandler{svc:svc }
}