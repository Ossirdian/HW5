package postgres

import (
	"context"
	"errors"
	"fmt"
	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5"
)

const pendingTransactionStatus = "pending"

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

func (s *Storage) GetUserOrderHistory(ctx context.Context, email string) ([]models.OrderDetail, error) {
	const fn = "storage.postgres.order.GetUserOrderHistory"

	rows, err := s.db.Query(ctx,
		`SELECT orders.id IS NOT NULL,
		        COALESCE(orders.id, 0),
		        COALESCE(orders.created_at, CURRENT_TIMESTAMP),
		        COALESCE(orders.total_price, 0),
		        COALESCE(products.name, ''),
		        COALESCE(order_items.quantity, 0),
		        COALESCE(transactions.status, '')
		 FROM users
		 LEFT JOIN orders ON orders.user_id = users.id
		 LEFT JOIN order_items ON order_items.order_id = orders.id
		 LEFT JOIN products ON products.id = order_items.product_id
		 LEFT JOIN transactions ON transactions.order_id = orders.id
		 WHERE users.email = $1
		 ORDER BY orders.created_at DESC NULLS LAST, order_items.id`,
		email,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	history := make([]models.OrderDetail, 0)
	userFound := false
	for rows.Next() {
		userFound = true
		var hasOrder bool
		var detail models.OrderDetail
		if err := rows.Scan(
			&hasOrder,
			&detail.OrderID,
			&detail.OrderCreatedAt,
			&detail.TotalPrice,
			&detail.ProductName,
			&detail.Quantity,
			&detail.TransactionStatus,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		if !hasOrder {
			continue
		}
		history = append(history, detail)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	if !userFound {
		return nil, fmt.Errorf("%s: %w: email=%s", fn, storage.ErrNotFound, email)
	}

	return history, nil
}

func (s *Storage) PlaceOrder(ctx context.Context, userEmail string, items []models.OrderItem) (orderID int, err error) {
	const fn = "storage.postgres.order.PlaceOrder"

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: begin transaction: %w", fn, err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = errors.Join(err, fmt.Errorf("%s: rollback: %w", fn, rollbackErr))
		}
	}()

	var userID int
	if err := tx.QueryRow(ctx,
		`SELECT id FROM users WHERE email = $1`,
		userEmail).Scan(&userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w: email=%s", fn, storage.ErrNotFound, userEmail)
		}
		return 0, fmt.Errorf("%s: find user: %w", fn, err)
	}

	var totalPrice float64
	for _, item := range items {
		var price float64
		err := tx.QueryRow(ctx,
			`UPDATE products
             SET stock = stock - $1
             WHERE id = $2 AND stock >= $1
             RETURNING price`,
			item.Quantity, item.ProductID,
		).Scan(&price)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				var productExists bool
				if err := tx.QueryRow(ctx,
					`SELECT EXISTS (SELECT 1 FROM products WHERE id = $1)`,
					item.ProductID,
				).Scan(&productExists); err != nil {
					return 0, fmt.Errorf("%s: check product: %w", fn, err)
				}
				if !productExists {
					return 0, fmt.Errorf("%s: %w: product id=%d", fn, storage.ErrNotFound, item.ProductID)
				}
				return 0, fmt.Errorf("%s: %w: product %d has insufficient stock",
					fn, storage.ErrInvalidInput, item.ProductID)
			}
			return 0, fmt.Errorf("%s: update product stock: %w", fn, err)
		}

		totalPrice += price * float64(item.Quantity)
	}

	if err := tx.QueryRow(ctx,
		`INSERT INTO orders (user_id, total_price) VALUES ($1, $2) RETURNING id`,
		userID, totalPrice,
	).Scan(&orderID); err != nil {
		return 0, fmt.Errorf("%s: create order: %w", fn, err)
	}

	for _, item := range items {
		if _, err := tx.Exec(ctx,
			`INSERT INTO order_items (order_id, product_id, quantity) VALUES ($1, $2, $3)`,
			orderID, item.ProductID, item.Quantity,
		); err != nil {
			return 0, fmt.Errorf("%s: add order item: %w", fn, err)
		}
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO transactions (order_id, amount, status) VALUES ($1, $2, $3)`,
		orderID, totalPrice, pendingTransactionStatus,
	); err != nil {
		return 0, fmt.Errorf("%s: create transaction record: %w", fn, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: commit transaction: %w", fn, err)
	}

	return orderID, nil
}
