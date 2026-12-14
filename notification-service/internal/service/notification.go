package service

import (
	"math/rand/v2"
	"sync"
	"time"

	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/model"
)

type NotificationService struct {
	mu sync.RWMutex
	notifications map[int64]model.Notification
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		notifications : make(map[int64]model.Notification), 
	}
}

func (n *NotificationService) create(req model.CreateNotificationRequest) model.Notification{
	notification := model.Notification{
		ID: rand.IntN(11),
		UserID: req.UserID,
		OrderID : req.OrderID,
		EventID : "eventID",
		Channel  : "eventID",
		IsRead : false,
		Content : "sending notification service", 
		CreatedAt : time.Now().UTC() ,
		UpdatedAt :  time.Now().UTC() ,
		
	}
	n.mu.Lock()
	n.notifications[notification.UserID] = notification
	n.mu.Unlock()

	return notification
}


func getAl