package model

import "time"

type NotificationStatus string

const (
	NotifyPending NotificationStatus = "PENDING"
	NotifySent    NotificationStatus = "SENT"
	NotifyFailed  NotificationStatus = "FAILED"
)

type Notification struct {
	ID        string             `json:"id"`
	UserID    int64              `json:"userId"`
	OrderID   string             `json:"orderId,omitempty"`
	Channel   string             `json:"channel"`
	Message   string             `json:"message"`
	Status    NotificationStatus `json:"status"`
	CreatedAt time.Time          `json:"createdAt"`
	SentAt    *time.Time         `json:"sentAt,omitempty"`
}

type CreateNotificationRequest struct {
	UserID  int64  `json:"userId"`
	OrderID string `json:"orderId"`
	Channel string `json:"channel"`
	Message string `json:"message"`
}

type UpdateNotificationStatusRequest struct {
	Status NotificationStatus `json:"status"`
}