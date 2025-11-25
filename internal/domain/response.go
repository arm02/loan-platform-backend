package domain

import "github.com/gofiber/fiber/v2"

type ApiResponse struct {
	Success bool        `json:"success"`
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func SuccessResponse(c *fiber.Ctx, status int, data interface{}) error {
	return c.Status(status).JSON(ApiResponse{
		Success: true,
		Code:    status,
		Data:    data,
	})
}

func ErrorResponse(c *fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(ApiResponse{
		Success: false,
		Code:    status,
		Error:   err.Error(),
	})
}
