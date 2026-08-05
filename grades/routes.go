package grades

import (
	"student-archive/middlewares"

	"github.com/gofiber/fiber/v3"
)

func Routes(app fiber.Router) {

	app.Get("/grades", middlewares.Middleware, GetGrades)
	app.Get("/grades/students/:id", middlewares.Middleware, GetBonus)
	app.Get("/grades/:id", middlewares.Middleware, GetGradeByID)
	app.Post("/grades", middlewares.Middleware, AddGrades)
	app.Delete("/grades/:id", middlewares.Middleware, DeleteGrades)
	app.Patch("/grades/:id", middlewares.Middleware, UpdateGrades)

}

////////\
///////	 \
//////    \
/////------\
////        \
///          \
