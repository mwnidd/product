package e2e_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"

	producthttp "github.com/example/product-service/internal/product/delivery/http"
	"github.com/example/product-service/internal/product/domain"
	"github.com/example/product-service/internal/product/usecase"
)

type inMemoryRepository struct {
	items map[string]*domain.Product
}

func newInMemoryRepository() *inMemoryRepository {
	return &inMemoryRepository{items: map[string]*domain.Product{}}
}

func (r *inMemoryRepository) Create(ctx context.Context, product *domain.Product) error {
	r.items[product.ID] = product
	return nil
}

func (r *inMemoryRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	product, ok := r.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	return product, nil
}

func (r *inMemoryRepository) Update(ctx context.Context, product *domain.Product) error {
	r.items[product.ID] = product
	return nil
}

func TestProductFlow(t *testing.T) {
	repo := newInMemoryRepository()
	createUC := usecase.NewCreateProductUseCase(repo)
	patchUC := usecase.NewPatchProductUseCase(repo)
	handler := producthttp.NewHandler(createUC, patchUC)
	app := fiber.New()
	app.Post("/product", handler.CreateProduct)
	app.Patch("/product/:id", handler.PatchProduct)

	createReq := httptest.NewRequest(fiber.MethodPost, "/product", strings.NewReader(`{
		"name":"Notebook",
		"description":"starter",
		"sale_price":99.99,
		"price":149.99
	}`))
	createReq.Header.Set("Content-Type", "application/json")

	createResp, err := app.Test(createReq)
	require.NoError(t, err)
	require.Equal(t, 201, createResp.StatusCode)

	var createBody struct {
		Successful bool `json:"successful"`
		Data       struct {
			Data1 string `json:"data1"`
			Data2 string `json:"data2"`
		} `json:"data"`
	}
	err = json.NewDecoder(createResp.Body).Decode(&createBody)
	require.NoError(t, err)
	require.True(t, createBody.Successful)
	require.NotEmpty(t, createBody.Data.Data1)
	_, err = time.Parse(time.RFC3339, createBody.Data.Data2)
	require.NoError(t, err)

	patchReq := httptest.NewRequest(fiber.MethodPatch, "/product/"+createBody.Data.Data1, strings.NewReader(`{
		"description":null,
		"price":159.99
	}`))
	patchReq.Header.Set("Content-Type", "application/json")

	patchResp, err := app.Test(patchReq)
	require.NoError(t, err)
	require.Equal(t, 200, patchResp.StatusCode)
}
