package service

import (
	"math/rand/v2"
	"sync"
	"time"
	"errors"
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

func (n *NotificationService) Create(req model.CreateNotificationRequest) model.Notification{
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


func (n *NotificationService) GetAll() []model.Notification {
	n.mu.RLock()
	defer n.mu.RUnlock()
	
	results := make([]model.Notification, 0, len(n.notifications))
	for _, notification := range n.notifications {
		results = append(results, notification)
			
	}
	return results	
}

var ErrInventoryNotFound = errors.New("Notification not found")

func (s *NotificationService) GetByID(id int64) (model.Notification, error) {
		s.mu.RLock()
		defer s.mu.RUnlock()
	
		notification, exists := s.notifications[id]
		if !exists {
			return model.Notification{}, ErrInventoryNotFound
		}
		return notification, nil
	}
