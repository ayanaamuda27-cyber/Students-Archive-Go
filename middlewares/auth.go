package middlewares

import (
	"student-archive/teachers"

	"github.com/gofiber/fiber/v3"
)

func Middleware(c fiber.Ctx) error {
	token := c.Get("Authorization")
	for i := 0; i < len(teachers.Teachers); i++ {
		if token == teachers.Teachers[i].Token {
			return c.Next()
		}
	}
	return c.Status(401).JSON(fiber.Map{
		"message": "token is wrong",
	})
}
