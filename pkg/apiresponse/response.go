package apiresponse

import "github.com/gofiber/fiber/v2"

type Response struct {
	Successful bool        `json:"successful"`
	ErrorCode  string      `json:"error_code"`
	Data       interface{} `json:"data,omitempty"`
}

func Success(c *fiber.Ctx, status int, data interface{}) error {
	return c.Status(status).JSON(Response{
		Successful: true,
		ErrorCode:  "",
		Data:       data,
	})
}

func Error(c *fiber.Ctx, status int, code string) error {
	return c.Status(status).JSON(Response{
		Successful: false,
		ErrorCode:  code,
	})
}
