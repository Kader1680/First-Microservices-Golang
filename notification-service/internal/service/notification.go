package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Kader1680/First-Microservices-Golang/notification-service/internal/model"
)

var ErrNotificationNotFound = errors.New("notification not found")

type NotificationService struct {
	db *pgxpool.Pool
}

func NewNotificationService(db *pgxpool.Pool) *NotificationService {
	return &NotificationService{db: db}
}

func (s *NotificationService) GetAll(ctx context.Context) ([]model.Notification, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, user_id, COALESCE(order_id::text, ''), channel, message, status, created_at, sent_at
		FROM notifications ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Notification, 0)
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.OrderID, &n.Channel, &n.Message, &n.Status, &n.CreatedAt, &n.SentAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (s *NotificationService) GetByID(ctx context.Context, id string) (model.Notification, error) {
	var n model.Notification
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, COALESCE(order_id::text, ''), channel, message, status, created_at, sent_at
		FROM notifications WHERE id = $1
	`, id).Scan(&n.ID, &n.UserID, &n.OrderID, &n.Channel, &n.Message, &n.Status, &n.CreatedAt, &n.SentAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Notification{}, ErrNotificationNotFound
	}
	return n, err
}

func (s *NotificationService) Create(ctx context.Context, req model.CreateNotificationRequest) (model.Notification, error) {
	channel := req.Channel
	if channel == "" {
		channel = "EMAIL"
	}

	var orderIDParam any
	if req.OrderID != "" {
		orderIDParam = req.OrderID
	}

	n := model.Notification{
		ID:        uuid.NewString(),
		UserID:    req.UserID,
		OrderID:   req.OrderID,
		Channel:   channel,
		Message:   req.Message,
		Status:    model.NotifyPending,
		CreatedAt: time.Now().UTC(),
	}

	err := s.db.QueryRow(ctx, `
		INSERT INTO notifications (id, user_id, order_id, channel, message, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, COALESCE(order_id::text, ''), channel, message, status, created_at, sent_at
	`, n.ID, n.UserID, orderIDParam, n.Channel, n.Message, n.Status, n.CreatedAt).
		Scan(&n.ID, &n.UserID, &n.OrderID, &n.Channel, &n.Message, &n.Status, &n.CreatedAt, &n.SentAt)

	return n, err
}

func (s *NotificationService) UpdateStatus(ctx context.Context, id string, status model.NotificationStatus) (model.Notification, error) {
	var n model.Notification
	err := s.db.QueryRow(ctx, `
		UPDATE notifications
		SET status = $2,
		    sent_at = CASE WHEN $2 = 'SENT' THEN NOW() ELSE sent_at END
		WHERE id = $1
		RETURNING id, user_id, COALESCE(order_id::text, ''), channel, message, status, created_at, sent_at
	`, id, status).Scan(&n.ID, &n.UserID, &n.OrderID, &n.Channel, &n.Message, &n.Status, &n.CreatedAt, &n.SentAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Notification{}, ErrNotificationNotFound
	}
	return n, err
}