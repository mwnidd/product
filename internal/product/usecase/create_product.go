package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/example/product-service/internal/product/domain"
	"github.com/example/product-service/internal/product/port"
)

type TimeProvider interface {
	Now() time.Time
}

type CreateProductInput struct {
	Name        string
	Description *string
	SalePrice   *float64
	Price       float64
}

type CreateProductOutput struct {
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
}

type CreateProductUseCase struct {
	repo port.ProductRepository
	time TimeProvider
}

func NewCreateProductUseCase(repo port.ProductRepository) *CreateProductUseCase {
	return &CreateProductUseCase{repo: repo, time: timeProvider{}}
}

func (uc *CreateProductUseCase) Execute(ctx context.Context, input CreateProductInput) (*CreateProductOutput, error) {
	product, err := domain.NewProduct(input.Name, input.Description, input.SalePrice, input.Price, uc.time.Now())
	if err != nil {
		return nil, mapDomainError(err)
	}

	if err := uc.repo.Create(ctx, product); err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}

	return &CreateProductOutput{
		Data1: product.ID,
		Data2: product.CreatedAt.Format(time.RFC3339),
	}, nil
}

func mapDomainError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidName),
		errors.Is(err, domain.ErrInvalidPrice),
		errors.Is(err, domain.ErrInvalidSalePrice):
		return ErrValidation
	default:
		return err
	}
}

func mapRepositoryError(err error) error {
	if errors.Is(err, domain.ErrProductNotFound) {
		return ErrNotFound
	}
	return err
}
