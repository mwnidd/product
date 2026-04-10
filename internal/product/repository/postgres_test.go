package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/example/product-service/internal/product/domain"
	"github.com/example/product-service/internal/product/repository"
)

func TestPostgresRepository_Integration(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS products (
			id UUID PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NULL,
			sale_price DOUBLE PRECISION NULL,
			price DOUBLE PRECISION NOT NULL,
			created_at TIMESTAMPTZ NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL
		)
	`)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `TRUNCATE TABLE products`)
	require.NoError(t, err)

	repo := repository.NewPostgresRepository(pool)
	description := "initial"
	salePrice := 80.0
	product, err := domain.NewProduct("Notebook", &description, &salePrice, 100, time.Now())
	require.NoError(t, err)

	err = repo.Create(ctx, product)
	require.NoError(t, err)

	stored, err := repo.GetByID(ctx, product.ID)
	require.NoError(t, err)
	require.Equal(t, product.Name, stored.Name)

	newDescription := "updated"
	err = stored.ApplyPatch(domain.PatchInput{
		Description: domain.OptionalNullableString{Set: true, Value: &newDescription},
	}, time.Now())
	require.NoError(t, err)

	err = repo.Update(ctx, stored)
	require.NoError(t, err)
}
