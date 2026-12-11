package model
import ("github.com/google/uuid"
	   "time")

type OrdreStatus string
const (
	PendingStatus OrdreStatus = "pending"
	ShippedStatus OrdreStatus = "Shipped"
	CancelledStatus OrdreStatus = "Cancelled"
	ConfirmedStatus  OrdreStatus = "Confirmed"
)

type OrderItem struct {
	ProductId  string   `json:"product_id"`
	Quantity   int 		`json:"quantity"`
	Price      float64  `json:"price"`
	
}

type Order struct {

	ID     		 uuid.UUID  `json:"id"`
	UserID       string  	`json:"userId"`
	Items    	[]OrderItem  `json:"items"`
	Status 		 OrdreStatus `json:"status"`
	TotalAmount  float64 	 `json:"totalAmount"`
	CreatedAt    time.Time 	 `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateOrderRequest struct {
	ID     		 uuid.UUID  `json:"id"`
	UserID       string  	`json:"userId"`
	Items    	[]OrderItem  `json:"items"`
}

type UpdatedOrderRequest struct {
	ID     		 uuid.UUID    `json:"id"`
	Status    	 OrdreStatus  `json:"status"`
}
type CreateOrderResponse struct {
	ID     		 uuid.UUID  `json:"id"`
	UserID       string  	`json:"userId"`
	Items    	[]OrderItem  `json:"items"`
	Status 		 OrdreStatus `json:"status"`
	TotalAmount  float64 	 `json:"totalAmount"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}