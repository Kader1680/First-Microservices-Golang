package service

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Kader1680/First-Microservices-Golang/inventory-service/internal/model"
)

var (
	ErrProductNotFound   = errors.New("product not found in inventory")
	ErrInsufficientStock = errors.New("insufficient stock available")
	ErrProductExists     = errors.New("product already exists in inventory")
)

type InventoryService struct {
	db *pgxpool.Pool
}

func NewInventoryService(db *pgxpool.Pool) *InventoryService {
	return &InventoryService{db: db}
}

func (s *InventoryService) GetAll(ctx context.Context) ([]model.Inventory, error) {
	rows, err := s.db.Query(ctx, `
		SELECT product_id, name, quantity, reserved, updated_at
		FROM inventory ORDER BY product_id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Inventory, 0)
	for rows.Next() {
		var item model.Inventory
		if err := rows.Scan(&item.ProductID, &item.Name, &item.Quantity, &item.Reserved, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *InventoryService) GetByProductID(ctx context.Context, productID int64) (model.Inventory, error) {
	var item model.Inventory
	err := s.db.QueryRow(ctx, `
		SELECT product_id, name, quantity, reserved, updated_at
		FROM inventory WHERE product_id = $1
	`, productID).Scan(&item.ProductID, &item.Name, &item.Quantity, &item.Reserved, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Inventory{}, ErrProductNotFound
	}
	return item, err
}

func (s *InventoryService) Create(ctx context.Context, req model.CreateInventoryRequest) (model.Inventory, error) {
	var item model.Inventory
	err := s.db.QueryRow(ctx, `
		INSERT INTO inventory (product_id, name, quantity, reserved, updated_at)
		VALUES ($1, $2, $3, 0, NOW())
		RETURNING product_id, name, quantity, reserved, updated_at
	`, req.ProductId, req.Name, req.Quantity).Scan(&item.ProductID, &item.Name, &item.Quantity, &item.Reserved, &item.UpdatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return model.Inventory{}, ErrProductExists
	}
	return item, err
}

func (s *InventoryService) UpdateStock(ctx context.Context, productID int64, quantity int) (model.Inventory, error) {
	var item model.Inventory
	err := s.db.QueryRow(ctx, `
		UPDATE inventory SET quantity = $2, updated_at = NOW()
		WHERE product_id = $1
		RETURNING product_id, name, quantity, reserved, updated_at
	`, productID, quantity).Scan(&item.ProductID, &item.Name, &item.Quantity, &item.Reserved, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Inventory{}, ErrProductNotFound
	}
	return item, err
}

func (s *InventoryService) Reserve(ctx context.Context, productID int64, qty int) (model.Inventory, error) {
	var item model.Inventory
	err := s.db.QueryRow(ctx, `
		UPDATE inventory
		SET reserved = reserved + $2, updated_at = NOW()
		WHERE product_id = $1 AND (quantity - reserved) >= $2
		RETURNING product_id, name, quantity, reserved, updated_at
	`, productID, qty).Scan(&item.ProductID, &item.Name, &item.Quantity, &item.Reserved, &item.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		if _, checkErr := s.GetByProductID(ctx, productID); errors.Is(checkErr, ErrProductNotFound) {
			return model.Inventory{}, ErrProductNotFound
		}
		return model.Inventory{}, ErrInsufficientStock
	}
	return item, err
}