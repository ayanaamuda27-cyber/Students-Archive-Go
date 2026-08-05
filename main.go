package main

import (
	"student-archive/grades"
	"student-archive/students"
	subjects "student-archive/subject"
	"student-archive/teachers"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()
	teachers.Routes(app)
	students.Routes(app)
	subjects.Routes(app)
	grades.Routes(app)
	app.Listen(":8000")
}
