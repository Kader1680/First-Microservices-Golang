package service

import (
	"context"
	"errors"
	"time"

	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/client"
	"github.com/Kader1680/First-Microservices-Golang/order-service/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrOrderNotFound = errors.New("order not found")

type OrderService struct {
	db *pgxpool.Pool
	invClient *client.InventoryClient
}

func NewOrderService(db *pgxpool.Pool, invClient *client.InventoryClient) *OrderService {
	return &OrderService{db: db, invClient: invClient}
}

func (s *OrderService) GetAll(ctx context.Context) ([]model.Order, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, user_id, total_amount, status, created_at, updated_at
		FROM orders ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]model.Order, 0)
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		items, err := s.getOrderItems(ctx, o.ID.String())
		if err != nil {
			return nil, err
		}
		o.Items = items
		orders = append(orders, o)
	}
	return orders, nil
}

func (s *OrderService) GetByID(ctx context.Context, id string) (model.Order, error) {
	var o model.Order
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, total_amount, status, created_at, updated_at
		FROM orders WHERE id = $1
	`, id).Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return model.Order{}, err
	}

	items, err := s.getOrderItems(ctx, o.ID.String())
	if err != nil {
		return model.Order{}, err
	}
	o.Items = items
	return o, nil
}

func (s *OrderService) getOrderItems(ctx context.Context, orderID string) ([]model.OrderItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT product_id, quantity, price FROM order_items WHERE order_id = $1
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.OrderItem, 0)
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ProductId, &item.Quantity, &item.Price); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}


func (s *OrderService) releaseReserved(reserved []model.OrderItem) {
	if s.invClient == nil {
		return
	}
	for _, item := range reserved {
		_ = s.invClient.ReleaseStock(context.Background(), item.ProductId, int64(item.Quantity))
	}
}


func (s *OrderService) Create(ctx context.Context, req model.CreateOrderRequest) (model.Order, error) {
	var reserved []model.OrderItem
	if s.invClient != nil {
			for _, item := range req.Items {
				if err := s.invClient.ReserveStock(ctx, item.ProductId, int64(item.Quantity)); err != nil {
					s.releaseReserved(reserved)
					return model.Order{}, err
				}
				reserved = append(reserved, item)
			}
		}

	var total float64
	for _, item := range req.Items {
		total += item.Price * float64(item.Quantity)
	}

	now := time.Now().UTC()
	order := model.Order{
		ID:          uuid.New(),
		UserID:      req.UserID,
		Items:       req.Items,
		TotalAmount: total,
		Status:      model.PendingStatus,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return model.Order{}, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO orders (id, user_id, total_amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, order.ID, order.UserID, order.TotalAmount, order.Status, order.CreatedAt, order.UpdatedAt)
	if err != nil {
		return model.Order{}, err
	}

	for _, item := range order.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items (order_id, product_id, quantity, price)
			VALUES ($1, $2, $3, $4)
		`, order.ID, item.ProductId, item.Quantity, item.Price)
		if err != nil {
			return model.Order{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Order{}, err
	}

	

	return order, nil

	

}

func (s *OrderService) UpdateStatus(ctx context.Context, id string, status model.OrdreStatus) (model.Order, error) {
	var o model.Order
	err := s.db.QueryRow(ctx, `
		UPDATE orders SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, user_id, total_amount, status, created_at, updated_at
	`, id, status).Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return model.Order{}, err
	}
	o.Items, _ = s.getOrderItems(ctx, o.ID.String())
	return o, nil
}

func (s *OrderService) Delete(ctx context.Context, id string) error {
	cmd, err := s.db.Exec(ctx, `DELETE FROM orders WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrOrderNotFound
	}
	return nil
}