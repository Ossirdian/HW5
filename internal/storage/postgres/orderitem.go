package postgres

import (
	"context"
	"fmt"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"
)

func (s *Storage) AddOrderItem(ctx context.Context, ordItem models.OrderItem) error {
	const fn = "storage.postgres.orderitem.AddOrderItem"

	result, err := s.db.Exec(ctx,
		`INSERT INTO order_items (order_id, product_id, quantity)
		 SELECT $1, $2, $3
		 WHERE EXISTS (SELECT 1 FROM orders WHERE id = $1)
		   AND EXISTS (SELECT 1 FROM products WHERE id = $2)`,
		ordItem.OrderID, ordItem.ProductID, ordItem.Quantity,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w: order or product does not exist", fn, storage.ErrNotFound)
	}

	return nil
}

func (s *Storage) GetOrderItemsByOrderID(ctx context.Context, orderID int) ([]models.OrderItem, error) {
	const fn = "storage.postgres.orderitem.GetOrderItemsByOrderID"
	rows, err := s.db.Query(ctx,
		`SELECT id, order_id, product_id, quantity
		 FROM order_items
		 WHERE order_id = $1
		 ORDER BY id`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	orderItems := make([]models.OrderItem, 0)
	for rows.Next() {
		var ordItem models.OrderItem
		if err := rows.Scan(&ordItem.ID, &ordItem.OrderID, &ordItem.ProductID, &ordItem.Quantity); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		orderItems = append(orderItems, ordItem)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return orderItems, nil
}
