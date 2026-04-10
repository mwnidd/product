package usecase

import (
	"context"
	"fmt"

	"github.com/example/product-service/internal/product/domain"
	"github.com/example/product-service/internal/product/port"
)

type PatchProductInput struct {
	ID          string
	Name        *string
	Description OptionalNullableString
	SalePrice   OptionalNullableFloat64
	Price       *float64
}

type PatchProductUseCase struct {
	repo port.ProductRepository
	time TimeProvider
}

func NewPatchProductUseCase(repo port.ProductRepository) *PatchProductUseCase {
	return &PatchProductUseCase{repo: repo, time: timeProvider{}}
}

func (uc *PatchProductUseCase) Execute(ctx context.Context, input PatchProductInput) error {
	product, err := uc.repo.GetByID(ctx, input.ID)
	if err != nil {
		return mapRepositoryError(err)
	}

	if err := product.ApplyPatch(domain.PatchInput{
		Name: input.Name,
		Description: domain.OptionalNullableString{
			Set:   input.Description.Set,
			Value: input.Description.Value,
		},
		SalePrice: domain.OptionalNullableFloat64{
			Set:   input.SalePrice.Set,
			Value: input.SalePrice.Value,
		},
		Price: input.Price,
	}, uc.time.Now()); err != nil {
		return mapDomainError(err)
	}

	if err := uc.repo.Update(ctx, product); err != nil {
		return fmt.Errorf("update product: %w", err)
	}

	return nil
}
