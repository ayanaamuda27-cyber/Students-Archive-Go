package teachers

import (
	"github.com/gofiber/fiber/v3"
)

func Routes(app fiber.Router) {
	app.Post("/teacher/register", RegTeachers)
	app.Post("/teacher/login", LoginTeachers)
}
