package pkg

import "github.com/gofiber/fiber/v2"

func SendResponse(c *fiber.Ctx, status int, message string, data interface{}, error string) error {
	return c.Status(status).JSON(fiber.Map{
		"status":  status,
		"message": message,
		"data":    data,
		"error":   error,
	})
}
