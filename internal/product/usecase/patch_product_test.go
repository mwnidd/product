package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/example/product-service/internal/product/domain"
)

func TestPatchProductUseCase_Execute(t *testing.T) {
	product, err := domain.NewProduct("Notebook", nil, nil, 500, time.Now())
	require.NoError(t, err)

	repo := &mockRepository{
		createFn: func(ctx context.Context, product *domain.Product) error { return nil },
		getByID: func(ctx context.Context, id string) (*domain.Product, error) {
			require.Equal(t, product.ID, id)
			return product, nil
		},
		updateFn: func(ctx context.Context, updated *domain.Product) error {
			require.Equal(t, "Book", updated.Name)
			return nil
		},
	}

	uc := NewPatchProductUseCase(repo)
	uc.time = fixedTime{value: time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)}

	name := "Book"
	err = uc.Execute(context.Background(), PatchProductInput{
		ID:   product.ID,
		Name: &name,
	})
	require.NoError(t, err)
}

func TestPatchProductUseCase_NotFound(t *testing.T) {
	repo := &mockRepository{
		createFn: func(ctx context.Context, product *domain.Product) error { return nil },
		getByID: func(ctx context.Context, id string) (*domain.Product, error) {
			return nil, domain.ErrProductNotFound
		},
		updateFn: func(ctx context.Context, updated *domain.Product) error { return nil },
	}

	uc := NewPatchProductUseCase(repo)
	err := uc.Execute(context.Background(), PatchProductInput{ID: "missing"})
	require.ErrorIs(t, err, ErrNotFound)
}
