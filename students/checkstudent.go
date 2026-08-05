package students

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)
func VerityMiddleware(c fiber.Ctx)error {
	id , _ := strconv.Atoi(c.Params("id"))
	for _ , student := range Students {
		if student.ID == id  {
			return c.Next()

		}
	}
	return c.Status(404).JSON("Not found")
}