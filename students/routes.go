package students

import (
	"student-archive/middlewares"

	"github.com/gofiber/fiber/v3"
)

func Routes(app fiber.Router) {
	app.Get("/students", middlewares.Middleware, GetStudents)
	app.Post("/students", middlewares.Middleware, AddStudents)
	app.Delete("/students/:id", middlewares.Middleware, VerityMiddleware, DeleteStudents)
	app.Patch("/students/:id", middlewares.Middleware, VerityMiddleware, UpdateStudents)
	app.Get("/students/:id", middlewares.Middleware, VerityMiddleware, GetStudentID)
}
