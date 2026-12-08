package postgres

import (
	"context"
	"fmt"

	"go-pet-shop/internal/models"
)

func (s *Storage) AddOrderItem(ctx context.Context, ordItem models.OrderItem) error {
	const fn = "storage.postgres.orderitem.AddOrderItem"

	_, err := s.db.Exec(ctx,
		`INSERT INTO order_items (order_id, product_id, quantity) VALUES ($1, $2, $3)`,
		ordItem.OrderID, ordItem.ProductID, ordItem.Quantity,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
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
