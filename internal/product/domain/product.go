package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidName      = errors.New("invalid product name")
	ErrInvalidPrice     = errors.New("invalid product price")
	ErrInvalidSalePrice = errors.New("invalid product sale price")
	ErrProductNotFound  = errors.New("product not found")
)

type Product struct {
	ID          string
	Name        string
	Description *string
	SalePrice   *float64
	Price       float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type PatchInput struct {
	Name        *string
	Description OptionalNullableString
	SalePrice   OptionalNullableFloat64
	Price       *float64
}

type OptionalNullableString struct {
	Set   bool
	Value *string
}

type OptionalNullableFloat64 struct {
	Set   bool
	Value *float64
}

func NewProduct(name string, description *string, salePrice *float64, price float64, now time.Time) (*Product, error) {
	product := &Product{
		ID:          uuid.NewString(),
		Name:        strings.TrimSpace(name),
		Description: description,
		SalePrice:   salePrice,
		Price:       price,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}

	if err := product.Validate(); err != nil {
		return nil, err
	}

	return product, nil
}

func (p *Product) ApplyPatch(input PatchInput, now time.Time) error {
	if input.Name != nil {
		p.Name = strings.TrimSpace(*input.Name)
	}
	if input.Description.Set {
		p.Description = input.Description.Value
	}
	if input.SalePrice.Set {
		p.SalePrice = input.SalePrice.Value
	}
	if input.Price != nil {
		p.Price = *input.Price
	}

	p.UpdatedAt = now.UTC()
	return p.Validate()
}

func (p *Product) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return ErrInvalidName
	}
	if p.Price <= 0 {
		return ErrInvalidPrice
	}
	if p.SalePrice != nil && *p.SalePrice < 0 {
		return ErrInvalidSalePrice
	}

	return nil
}
