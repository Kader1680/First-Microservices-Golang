package model

import "time"

type Inventory struct {
	ProductID string `json:"product_id"`
	Name string `json:"name"`
	Quantity int `json:"quantity"`
	Reserved int `json:"reserved"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateInventoryRequest struct {

	ProductId string `json:"product_id"`
	Name string `json:"name"`
	Quantity int `json:"quantity"`
}


type UpdateInventoryRequest struct {

	Quantity int `json:"quantity"`
}
 
type ReservedInventoryRequest struct {

	Reserved int `json:"reserved"`
}
 