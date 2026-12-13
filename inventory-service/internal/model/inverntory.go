package model

import "time"

type Inventory struct {
	ID int64 `json:"id"`
	ProductID int64 `json:"product_id"`
	Name string `json:"name"`
	Quantity int `json:"quantity"`
	Reserved int `json:"reserved"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateInventoryRequest struct {

	ID int64 `json:"id"`
	ProductId int64 `json:"product_id"`
	Name string `json:"name"`
	Quantity int `json:"quantity"`
}

type CreateInventoryResponse struct {
	ID int64 `json:"id"`
	ProductId int64 `json:"product_id"`
	Name string `json:"name"`
	Quantity int `json:"quantity"`
	Reserved int `json:"reserved"`
	UpdatedAt time.Time `json:"updated_at"`
	
}


type UpdateQuantityRequest struct {

	Quantity int `json:"quantity"`
}
 
type ReserveStockRequest struct {

	ProductID int64 `json:"product_id"`
	Quantity  int    `json:"quantity"`
}
