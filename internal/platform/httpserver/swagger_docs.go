package httpserver

import (
	_ "embed"
	"strings"

	"github.com/gofiber/fiber/v2"
)

//go:embed swagger_spec.yaml
var swaggerSpecYAML string

func Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"successful": true})
}

func SwaggerSpec(c *fiber.Ctx) error {
	c.Type("yaml")
	return c.SendString(swaggerSpecYAML)
}

func SwaggerUI(c *fiber.Ctx) error {
	c.Type("html")
	return c.SendString(strings.TrimSpace(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Product Service API Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: "/api-docs/swagger-spec.yaml",
      dom_id: "#swagger-ui"
    });
  </script>
</body>
</html>`))
}
