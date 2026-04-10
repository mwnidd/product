package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/example/product-service/internal/product/domain"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, product *domain.Product) error {
	const query = `
		INSERT INTO products (id, name, description, sale_price, price, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		product.ID,
		product.Name,
		product.Description,
		product.SalePrice,
		product.Price,
		product.CreatedAt,
		product.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}

	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	const query = `
		SELECT id, name, description, sale_price, price, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var product domain.Product
	err := row.Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.SalePrice,
		&product.Price,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select product: %w", err)
	}

	return &product, nil
}

func (r *PostgresRepository) Update(ctx context.Context, product *domain.Product) error {
	const query = `
		UPDATE products
		SET name = $2,
		    description = $3,
		    sale_price = $4,
		    price = $5,
		    updated_at = $6
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		product.ID,
		product.Name,
		product.Description,
		product.SalePrice,
		product.Price,
		product.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return domain.ErrProductNotFound
	}

	return nil
}
