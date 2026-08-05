package teachers

import (
	// "strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func RegTeachers(c fiber.Ctx) error {
	var newTeacher Teacher

	if err := c.Bind().Body(&newTeacher); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Invalid request body.",
		})
	}
	for i := 0; i < len(Teachers); i++ {
		if Teachers[i].Email == newTeacher.Email {
			return c.Status(400).JSON(fiber.Map{
				"message": "Email already exists.",
			})
		}
	}
	Teachers = append(Teachers, newTeacher)

	return c.Status(201).JSON(newTeacher)

}

func GenerateToken() string {
	return uuid.New().String()
}

func LoginTeachers(c fiber.Ctx) error {

	var login Teacher

	if err := c.Bind().Body(&login); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Invalid request body.",
		})
	}
	for i := 0; i < len(Teachers); i++ {
		if Teachers[i].Email == login.Email {
			if Teachers[i].Password == login.Password {
				token := GenerateToken()

				Teachers[i].Token = token
				return c.JSON(fiber.Map{
					"message": "Login Successfully",
					"token":   token,
				})
			}

			return c.Status(401).JSON(fiber.Map{
				"message": "Wrong Password",
			})
		}
	}
	return c.Status(404).JSON(fiber.Map{
		"message": "Email Not Found",
	})
}

// // Get all students.
// func GetTeacher(c fiber.Ctx) error {
// 	return c.JSON(Teachers)
// }

// // Get a student by ID.
// func GetTeacherID(c fiber.Ctx) error {
// 	teacherID, _ := strconv.Atoi(c.Params("id"))

// 	for i := 0; i < len(Teachers); i++ {
// 		if Teachers[i].TeacherID == teacherID {
// 			return c.JSON(fiber.Map{
// 				"data": Teachers[i],
// 			})
// 		}
// 	}

// 	return c.Status(400).JSON(fiber.Map{
// 		"message": "Error 400: Teacher not found.",
// 	})
// }

// func AddTeacher(c fiber.Ctx) error {
// 	var newTeacher Teacher

// 	// Parse the request body.
// 	if err := c.Bind().Body(&newTeacher); err != nil {
// 		return c.Status(400).JSON(fiber.Map{
// 			"message": "Error 400: Invalid request body.",
// 		})
// 	}

// 	Teachers = append(Teachers, newTeacher)

// 	return c.Status(201).JSON(newTeacher)
// }

// // Delete a student by ID.
// func DeleteTeacher(c fiber.Ctx) error {
// 	teacherID, err := strconv.Atoi(c.Params("id"))
// 	if err != nil {
// 		return c.Status(400).JSON(fiber.Map{
// 			"message": "Error 400: Invalid student ID.",
// 		})
// 	}

// 	for i, Teacher := range Teachers {
// 		if Teacher.TeacherID == teacherID {
// 			Teachers = append(Teachers[:i], Teachers[i+1:]...)

// 			return c.JSON(fiber.Map{
// 				"data": Teachers,
// 			})
// 		}
// 	}

// 	return c.Status(400).JSON(fiber.Map{
// 		"message": "Error 400: Teacher not found.",
// 	})
// }

// // Update an existing student.
// func UpdateTeacher(c fiber.Ctx) error {
// 	var updateTeacher Teacher

// 	teacherID, _ := strconv.Atoi(c.Params("id"))

// 	// Parse the updated data.
// 	if err := c.Bind().Body(&updateTeacher); err != nil {
// 		return c.Status(500).JSON(fiber.Map{
// 			"message": "Error 500: Failed to process request.",
// 		})
// 	}

// 	for i := 0; i < len(Teachers); i++ {
// 		if teacherID == Teachers[i].TeacherID {

// 			if updateTeacher.Name != "" {
// 				Teachers[i].Name = updateTeacher.Name
// 			}
// 			return c.Status(200).JSON(fiber.Map{
// 				"data": updateTeacher,
// 			})
// 		}
// 	}

// 	return c.Status(404).JSON(fiber.Map{
// 		"message": "Error 404: Teacher not found.",
// 	})
// }
