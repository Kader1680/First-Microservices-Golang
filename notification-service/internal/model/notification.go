package model
import "time"

type Notification struct {
	ID int `json:"id"`  
	UserID int64 `json:"user_id"` 
	OrderID int64 `json:"order_id"` 
	EventID string `json:"event_id"` 
	Channel string `json:"channel"` 
	IsRead bool `json:"is_read"` 
	Content string `json:"content"` 
	CreatedAt    time.Time 	 `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	
}

type CreateNotificationRequest struct {
	UserID int64 `json:"user_id"` 
	OrderID int64 `json:"order_id"` 
	Content string `json:"content"` 
}