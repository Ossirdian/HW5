package postgres

import (
	"context"
	"errors"
	"fmt"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5"
)

// ❗ Памятка - Контекст не должен создаваться через context.Background() внутри методов.
// Нужно пробросить ctx из main.go (или из вызывающего слоя) до уровня storage.
// Иначе тайм-ауты и отмены не будут работать — все запросы всегда будут выполняться
// с “вечным” background-контекстом.
// GetAllProducts - получает все продукты
func (s *Storage) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	const fn = "storage.postgres.product.GetAllProducts"

	rows, err := s.db.Query(ctx, `SELECT id, name, price, stock FROM products ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		products = append(products, p)
	}

	// Проверяем ошибки итерации
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return products, nil
}

// CreateProduct - создает продукт и возвращает его ID
func (s *Storage) CreateProduct(ctx context.Context, p models.Product) (int, error) {
	const fn = "storage.postgres.product.CreateProduct"

	var id int
	err := s.db.QueryRow(ctx,
		`INSERT INTO products (name, price, stock) VALUES ($1, $2, $3) RETURNING id`,
		p.Name, p.Price, p.Stock).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	return id, nil
}

// DeleteProduct - удаляет продукт по ID
func (s *Storage) DeleteProduct(ctx context.Context, id int) error {
	const fn = "storage.postgres.product.DeleteProduct"

	cmd, err := s.db.Exec(ctx,
		`DELETE FROM products WHERE id = $1`,
		id)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w: id=%d", fn, storage.ErrNotFound, id)
	}

	return nil
}

// UpdateProduct - обновляет продукт
func (s *Storage) UpdateProduct(ctx context.Context, p models.Product) error {
	const fn = "storage.postgres.product.UpdateProduct"

	cmd, err := s.db.Exec(ctx,
		`UPDATE products SET name = $1, price = $2, stock = $3 WHERE id = $4`,
		p.Name, p.Price, p.Stock, p.ID)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w: id=%d", fn, storage.ErrNotFound, p.ID)
	}

	return nil
}

func (s *Storage) GetProductByID(ctx context.Context, id int) (models.Product, error) {
	const fn = "storage.postgres.product.GetProductByID"

	var product models.Product
	err := s.db.QueryRow(ctx,
		`SELECT id, name, price, stock FROM products WHERE id = $1`,
		id,
	).Scan(&product.ID, &product.Name, &product.Price, &product.Stock)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Product{}, fmt.Errorf("%s: %w: id=%d", fn, storage.ErrNotFound, id)
		}
		return models.Product{}, fmt.Errorf("%s: %w", fn, err)
	}

	return product, nil
}

func (s *Storage) GetPopularProducts(ctx context.Context) ([]models.PopularProduct, error) {
	const fn = "storage.postgres.product.GetPopularProducts"

	rows, err := s.db.Query(ctx,
		`SELECT products.id, products.name, products.price, products.stock,
		        SUM(order_items.quantity)
		 FROM products
		 JOIN order_items ON order_items.product_id = products.id
		 JOIN orders ON orders.id = order_items.order_id
		 WHERE EXISTS (
		     SELECT 1
		     FROM transactions
		     WHERE transactions.order_id = orders.id
		       AND transactions.status = $1
		 )
		 GROUP BY products.id, products.name, products.price, products.stock
		 ORDER BY SUM(order_items.quantity) DESC`,
		pendingTransactionStatus,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	products := make([]models.PopularProduct, 0)
	for rows.Next() {
		var product models.PopularProduct
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Price,
			&product.Stock,
			&product.TotalSold,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return products, nil
}
