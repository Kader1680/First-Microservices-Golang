package service

import (
	"errors"
	"sync"
	"time"

	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/model"
	"github.com/google/uuid"
)

type OrderService struct {
	mu     sync.RWMutex
	orders map[string]model.Order
}

func NewOrderService() *OrderService {
	return &OrderService{
		orders: make(map[string]model.Order),
	}
}

func (s *OrderService) Create(req model.CreateOrderRequest) model.Order {
	var total float64

	for _, item := range req.Items {
		total += item.Price * float64(item.Quantity)
	}

	order := model.Order{
		ID:          uuid.New(),
		UserID:      req.UserID,
		Items:       req.Items,
		Status:      model.PendingStatus,
		TotalAmount: total,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	s.mu.Lock()
	s.orders[order.ID.String()] = order
	s.mu.Unlock()
	return order

}
func (s *OrderService) GetAll() []model.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	results := make([]model.Order, 0, len(s.orders))
	for _, order := range s.orders {
		results = append(results, order)
	}
	return results
}
func (s *OrderService) GetByID(id string) (model.Order, error) {

	s.mu.RLock()
	defer s.mu.RUnlock() 
	order, exists := s.orders[id]
	if !exists {
		return model.Order{}, errors.New("order not found")
	}

	return order, nil
}
func (s *OrderService) Delete(id string) error  {

	s.mu.RLock()
	defer s.mu.RUnlock() 
	if _, exists := s.orders[id]; !exists {
			return errors.New("order not found")
		}
	delete(s.orders, id)
	return nil
 
}
func (s *OrderService) Update(id string, status model.OrdreStatus) (model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	order, exists := s.orders[id]
	if !exists {
			return model.Order{}, errors.New("order not found")
	}
	order.Status = status
	order.UpdatedAt = time.Now().UTC()
	s.orders[id] = order
	return order, nil

	
}
