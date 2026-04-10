package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/example/product-service/internal/app"
	"github.com/example/product-service/internal/config"
	"github.com/example/product-service/internal/platform/httpserver"
)

func main() {
	cfg := config.MustLoad()

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("bootstrap application: %v", err)
	}
	defer application.Close()

	server := fiber.New()
	server.Get("/healthz", httpserver.Health)
	server.Get("/api-docs", httpserver.SwaggerUI)
	server.Get("/api-docs/swagger-spec.yaml", httpserver.SwaggerSpec)
	server.Post("/product", application.ProductHandler().CreateProduct)
	server.Patch("/product/:id", application.ProductHandler().PatchProduct)

	if err := server.Listen(application.Config().Address()); err != nil {
		log.Fatalf("start application: %v", err)
	}
}
