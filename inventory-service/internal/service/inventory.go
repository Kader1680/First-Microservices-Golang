package service

import (
	"errors"
	"sync"
	"time"

	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/model"
)
	
	type InventoryService struct {
		mu     sync.RWMutex
		inventories map[string]model.Inventory
	}
	
	func NewOrderService() *InventoryService {
		return &InventoryService{
			inventories: make(map[string]model.Inventory),
		}
	}
	
	func (s *InventoryService) Create(req model.CreateInventoryRequest) model.Inventory {
	 
	
		inventory := model.Inventory{
			 
	 		ProductID: req.ProductId,
			Name : req.Name ,
			Quantity: req.Quantity,
			UpdatedAt:   time.Now().UTC(),
		}
		s.mu.Lock()
		s.inventories[inventory.ProductID] = inventory
		s.mu.Unlock()
		return inventory
	
	}
	func (s *InventoryService) GetAll() []model.Inventory {
		s.mu.RLock()
		defer s.mu.RUnlock()
		
		results := make([]model.Inventory, 0, len(s.inventories))
		for _, inventory := range s.inventories {
			results = append(results, inventory)
		}
		return results
	}
	func (s *InventoryService) GetByID(id string) (model.Inventory, error) {
	
		s.mu.RLock()
		defer s.mu.RUnlock() 
		inventory, exists := s.inventories[id]
		if !exists {
			return model.Inventory{}, errors.New("inventory not found")
		}
	
		return inventory, nil
	}
	func (s *InventoryService) Delete(id string) error  {
	
		s.mu.RLock()
		defer s.mu.RUnlock() 
		if _, exists := s.inventories[id]; !exists {
				return errors.New("inventory not found")
			}
		delete(s.inventories, id)
		return nil
 
	}
	// func (s *InventoryService) Update(id string, status model.OrdreStatus) (model.Inventory, error) {
	// 	s.mu.Lock()
	// 	defer s.mu.Unlock()
	// 
	// 	order, exists := s.orders[id]
	// 	if !exists {
	// 			return model.Inventory{}, errors.New("order not found")
	// 	}
	// 	order.Status = status
	// 	order.UpdatedAt = time.Now().UTC()
	// 	s.orders[id] = order
	// 	return order, nil
	// 
	// 	
	// }
