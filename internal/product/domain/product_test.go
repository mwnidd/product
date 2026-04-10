package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/example/product-service/internal/product/domain"
)

func TestNewProduct_Validate(t *testing.T) {
	product, err := domain.NewProduct("Notebook", nil, nil, 100, time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.NotEmpty(t, product.ID)
	require.Equal(t, "Notebook", product.Name)
}

func TestProduct_ApplyPatch(t *testing.T) {
	description := "old"
	salePrice := 100.0
	product, err := domain.NewProduct("Notebook", &description, &salePrice, 200, time.Now())
	require.NoError(t, err)

	newDescription := "new"
	newPrice := 220.0
	err = product.ApplyPatch(domain.PatchInput{
		Description: domain.OptionalNullableString{Set: true, Value: &newDescription},
		Price:       &newPrice,
	}, time.Now())
	require.NoError(t, err)
	require.Equal(t, "new", *product.Description)
	require.Equal(t, 220.0, product.Price)
}

func TestProduct_ApplyPatch_Invalid(t *testing.T) {
	product, err := domain.NewProduct("Notebook", nil, nil, 200, time.Now())
	require.NoError(t, err)

	blank := " "
	err = product.ApplyPatch(domain.PatchInput{Name: &blank}, time.Now())
	require.ErrorIs(t, err, domain.ErrInvalidName)
}
