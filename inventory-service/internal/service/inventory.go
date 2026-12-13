package service

import (
	"errors"
	"sync"
	"time"

	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/model"
)
	
	type InventoryService struct {
		mu     sync.RWMutex
		inventories map[int64]model.Inventory
	}
	
	func NewOrderService() *InventoryService {
		return &InventoryService{
			inventories: make(map[int64]model.Inventory),
		}
	}
	
	func (s *InventoryService) Create(req model.CreateInventoryRequest) model.Inventory {
	 
	
		inventory := model.Inventory{

			ID: req.ID,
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
	var ErrInventoryNotFound = errors.New("inventory not found")
	
	func (s *InventoryService) GetByID(id int64) (model.Inventory, error) {
		s.mu.RLock()
		defer s.mu.RUnlock()
	
		inventory, exists := s.inventories[id]
		if !exists {
			return model.Inventory{}, ErrInventoryNotFound
		}
		return inventory, nil
	}
	// func (s *InventoryService) Delete(id string) error  {
	// 
	// 	s.mu.RLock()
	// 	defer s.mu.RUnlock() 
	// 	if _, exists := s.inventories[id]; !exists {
	// 			return errors.New("inventory not found")
	// 		}
	// 	delete(s.inventories, id)
	// 	return nil
 // 
	// }
	// 
	// 
	// 
	func (s *InventoryService) UpdateQuantity(id int64, quantity int) (model.Inventory, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
	
		inventory, exists := s.inventories[id]
		if !exists {
				return model.Inventory{}, errors.New("inventory not found")
		}
		inventory.Quantity = quantity
		inventory.UpdatedAt = time.Now().UTC()
		s.inventories[id] = inventory
		return inventory, nil
	}


	func (s *InventoryService) Reserve(productID int64, qty int) (model.Inventory, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
	
		item, exists := s.inventories[productID]
		if !exists {
			return model.Inventory{}, errors.New("Inventory not found")
		}
	
		available := item.Quantity - item.Reserved
		if available < qty {
			return model.Inventory{}, errors.New(" Insufficient Stock")
			
		}
	
		item.Reserved += qty
		item.UpdatedAt = time.Now().UTC()
		s.inventories[productID] = item
		return item, nil
	}
