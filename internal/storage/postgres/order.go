package postgres

import (
	"context"
	"errors"
	"fmt"
	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5"
)

func (s *Storage) CreateOrder(ctx context.Context, o models.Order) (int, error) {
	const fn = "storage.postgres.order.CreateOrder"

	var id int
	err := s.db.QueryRow(ctx,
		`INSERT INTO orders (user_id, total_price)
		 SELECT $1, $2
		 WHERE EXISTS (SELECT 1 FROM users WHERE id = $1)
		 RETURNING id`,
		o.UserID, o.TotalPrice,
	).Scan(&id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w: user id=%d", fn, storage.ErrNotFound, o.UserID)
		}
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	return id, nil
}

func (s *Storage) GetOrderByID(ctx context.Context, id int) (models.Order, error) {
	const fn = "storage.postgres.order.GetOrderByID"

	var order models.Order
	err := s.db.QueryRow(ctx,
		`SELECT id, user_id, total_price, created_at FROM orders WHERE id = $1`,
		id,
	).Scan(&order.ID, &order.UserID, &order.TotalPrice, &order.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Order{}, fmt.Errorf("%s: %w: id=%d", fn, storage.ErrNotFound, id)
		}
		return models.Order{}, fmt.Errorf("%s: %w", fn, err)
	}

	return order, nil
}

func (s *Storage) GetOrdersByUserEmail(ctx context.Context, email string) ([]models.Order, error) {
	const fn = "storage.postgres.order.GetOrdersByUserEmail"

	rows, err := s.db.Query(ctx,
		`SELECT orders.id IS NOT NULL,
		        COALESCE(orders.id, 0),
		        COALESCE(orders.user_id, 0),
		        COALESCE(orders.total_price, 0),
		        COALESCE(orders.created_at, CURRENT_TIMESTAMP)
		 FROM users
		 LEFT JOIN orders ON orders.user_id = users.id
		 WHERE users.email = $1
		 ORDER BY orders.id`,
		email,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	orders := make([]models.Order, 0)
	userFound := false
	for rows.Next() {
		userFound = true
		var hasOrder bool
		var order models.Order
		if err := rows.Scan(
			&hasOrder,
			&order.ID,
			&order.UserID,
			&order.TotalPrice,
			&order.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		if !hasOrder {
			continue
		}
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	if !userFound {
		return nil, fmt.Errorf("%s: %w: email=%s", fn, storage.ErrNotFound, email)
	}

	return orders, nil
}
