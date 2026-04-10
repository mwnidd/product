package http

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/example/product-service/internal/product/usecase"
	"github.com/example/product-service/pkg/apiresponse"
)

type createProductExecutor interface {
	Execute(ctx context.Context, input usecase.CreateProductInput) (*usecase.CreateProductOutput, error)
}

type patchProductExecutor interface {
	Execute(ctx context.Context, input usecase.PatchProductInput) error
}

type Handler struct {
	createUseCase createProductExecutor
	patchUseCase  patchProductExecutor
}

func NewHandler(createUseCase createProductExecutor, patchUseCase patchProductExecutor) *Handler {
	return &Handler{
		createUseCase: createUseCase,
		patchUseCase:  patchUseCase,
	}
}

func (h *Handler) CreateProduct(c *fiber.Ctx) error {
	var request CreateProductRequest
	if err := decodeBody(c.Body(), &request); err != nil {
		return apiresponse.Error(c, fiber.StatusBadRequest, "INVALID_REQUEST")
	}

	output, err := h.createUseCase.Execute(c.UserContext(), usecase.CreateProductInput{
		Name:        request.Name,
		Description: request.Description,
		SalePrice:   request.SalePrice,
		Price:       request.Price,
	})
	if err != nil {
		return handleError(c, err)
	}

	return apiresponse.Success(c, fiber.StatusCreated, output)
}

func (h *Handler) PatchProduct(c *fiber.Ctx) error {
	var request PatchProductRequest
	if err := decodeBody(c.Body(), &request); err != nil {
		return apiresponse.Error(c, fiber.StatusBadRequest, "INVALID_REQUEST")
	}

	var name *string
	if request.Name.Set {
		name = &request.Name.Value
	}

	var price *float64
	if request.Price.Set {
		price = &request.Price.Value
	}

	err := h.patchUseCase.Execute(c.UserContext(), usecase.PatchProductInput{
		ID:          c.Params("id"),
		Name:        name,
		Description: usecase.OptionalNullableString{Set: request.Description.Set, Value: request.Description.Value},
		SalePrice:   usecase.OptionalNullableFloat64{Set: request.SalePrice.Set, Value: request.SalePrice.Value},
		Price:       price,
	})
	if err != nil {
		return handleError(c, err)
	}

	return apiresponse.Success(c, fiber.StatusOK, nil)
}

func handleError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, usecase.ErrValidation):
		return apiresponse.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR")
	case errors.Is(err, usecase.ErrNotFound):
		return apiresponse.Error(c, fiber.StatusNotFound, "PRODUCT_NOT_FOUND")
	default:
		return apiresponse.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR")
	}
}
