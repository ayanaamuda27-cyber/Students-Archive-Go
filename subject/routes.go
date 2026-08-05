package subjects

import (
	"student-archive/middlewares"

	"github.com/gofiber/fiber/v3"
)

func Routes(app fiber.Router) {
	app.Get("/subjects", middlewares.Middleware, GetSubjects)
	app.Post("/subjects", middlewares.Middleware, AddSubjects)
	app.Delete("/subjects/:id", middlewares.Middleware, DeleteSubjects)
	app.Patch("/subjects/:id", middlewares.Middleware, UpdateSubjects)
	app.Get("/subjects/:id", middlewares.Middleware, GetSubjectID)
}
