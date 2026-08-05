package students

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// Get all students.
func GetStudents(c fiber.Ctx) error {
	return c.JSON(Students)
}

// Get a student by ID.
func GetStudentID(c fiber.Ctx) error {
	studentID, _ := strconv.Atoi(c.Params("id"))

	for i := 0; i < len(Students); i++ {
		if Students[i].ID == studentID {
			return c.JSON(fiber.Map{
				"data": Students[i],
			})
		}
	}

	return c.Status(400).JSON(fiber.Map{
		"message": "Error 400: Student not found.",
	})
}

// Add a new student.
func AddStudents(c fiber.Ctx) error {
	var newStudent Student

	// Parse the request body.
	if err := c.Bind().Body(&newStudent); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Invalid request body.",
		})
	}

	Students = append(Students, newStudent)

	return c.Status(201).JSON(newStudent)
}

// Delete a student by ID.
func DeleteStudents(c fiber.Ctx) error {
	studentID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Invalid student ID.",
		})
	}

	for i, student := range Students {
		if student.ID == studentID {
			Students = append(Students[:i], Students[i+1:]...)

			return c.JSON(fiber.Map{
				"data": Students,
			})
		}
	}

	return c.Status(400).JSON(fiber.Map{
		"message": "Error 400: Student not found.",
	})
}

// Update an existing student.
func UpdateStudents(c fiber.Ctx) error {
	var updatedStudent Student

	studentID, _ := strconv.Atoi(c.Params("id"))

	// Parse the updated data.
	if err := c.Bind().Body(&updatedStudent); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Error 500: Failed to process request.",
		})
	}

	for i := 0; i < len(Students); i++ {
		if studentID == Students[i].ID {

			// Update the student's name if a new value is provided.
			if updatedStudent.Name != "" && updatedStudent.Age != 0 && updatedStudent.Grade != "" {
				Students[i].Name = updatedStudent.Name
				Students[i].Age = updatedStudent.Age
				Students[i].Grade = updatedStudent.Grade
			}
			return c.Status(200).JSON(fiber.Map{
				"data": updatedStudent,
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"message": "Error 404: Student not found.",
	})
}
