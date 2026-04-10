package app

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/example/product-service/internal/config"
	"github.com/example/product-service/internal/platform/db"
	producthttp "github.com/example/product-service/internal/product/delivery/http"
	"github.com/example/product-service/internal/product/repository"
	"github.com/example/product-service/internal/product/usecase"
)

type Application struct {
	pool    *pgxpool.Pool
	cfg     config.Config
	handler *producthttp.Handler
}

func New(cfg config.Config) (*Application, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	repo := repository.NewPostgresRepository(pool)
	createUseCase := usecase.NewCreateProductUseCase(repo)
	patchUseCase := usecase.NewPatchProductUseCase(repo)
	handler := producthttp.NewHandler(createUseCase, patchUseCase)

	return &Application{
		pool:    pool,
		cfg:     cfg,
		handler: handler,
	}, nil
}

func (a *Application) Config() config.Config {
	return a.cfg
}

func (a *Application) ProductHandler() *producthttp.Handler {
	return a.handler
}

func (a *Application) Close() {
	a.pool.Close()
}
