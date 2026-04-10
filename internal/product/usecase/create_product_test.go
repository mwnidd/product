package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/example/product-service/internal/product/domain"
	"github.com/example/product-service/internal/product/port"
)

type mockRepository struct {
	createFn func(ctx context.Context, product *domain.Product) error
	getByID  func(ctx context.Context, id string) (*domain.Product, error)
	updateFn func(ctx context.Context, product *domain.Product) error
}

func (m *mockRepository) Create(ctx context.Context, product *domain.Product) error {
	return m.createFn(ctx, product)
}

func (m *mockRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	return m.getByID(ctx, id)
}

func (m *mockRepository) Update(ctx context.Context, product *domain.Product) error {
	return m.updateFn(ctx, product)
}

var _ port.ProductRepository = (*mockRepository)(nil)

func TestCreateProductUseCase_Execute(t *testing.T) {
	repo := &mockRepository{
		createFn: func(ctx context.Context, product *domain.Product) error {
			require.Equal(t, "Notebook", product.Name)
			return nil
		},
	}
	uc := NewCreateProductUseCase(repo)
	uc.time = fixedTime{value: time.Date(2026, 4, 10, 8, 0, 0, 0, time.UTC)}

	output, err := uc.Execute(context.Background(), CreateProductInput{
		Name:  "Notebook",
		Price: 500,
	})
	require.NoError(t, err)
	require.NotEmpty(t, output.Data1)
	require.Equal(t, "2026-04-10T08:00:00Z", output.Data2)
}

func TestCreateProductUseCase_ValidationError(t *testing.T) {
	repo := &mockRepository{
		createFn: func(ctx context.Context, product *domain.Product) error { return nil },
	}
	uc := NewCreateProductUseCase(repo)

	_, err := uc.Execute(context.Background(), CreateProductInput{
		Name:  "",
		Price: 500,
	})
	require.ErrorIs(t, err, ErrValidation)
}
