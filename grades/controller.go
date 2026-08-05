package grades

import (
	// "fmt"
	"strconv"

	"student-archive/students"
	subjects "student-archive/subject"

	"github.com/gofiber/fiber/v3"
)

// Get all grades.
func GetGrades(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"data": Grades,
	})
}

// Get a single grade by its ID.
func GetGradeByID(c fiber.Ctx) error {
	gradeID, _ := strconv.Atoi(c.Params("id"))

	for _, grade := range Grades {
		if grade.ID == gradeID {
			return c.JSON(fiber.Map{
				"data": grade,
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"message": "Error 404: Grade not found.",
	})
}

// Add a new grade.
func AddGrades(c fiber.Ctx) error {
	var newGrade Grade

	// Parse the request body.
	if err := c.Bind().Body(&newGrade); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Invalid request body.",
		})
	}
	foundstudent := false
	for i := 0; i < len(students.Students); i++ {
		if students.Students[i].ID == newGrade.StudentID {
			foundstudent = true
			break
		}
	}

	if !foundstudent {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Student not found.",
		})
	}
	foundsubject := false
	for i := 0; i < len(subjects.Subjects); i++ {
		if subjects.Subjects[i].ID == newGrade.SubjectID {
			foundsubject = true
			break
		}
	}
	if !foundsubject {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Subject not found.",
		})
	}
	Grades = append(Grades, newGrade)

	return c.Status(201).JSON(newGrade)
}

// Delete a grade by its ID.
func DeleteGrades(c fiber.Ctx) error {
	gradeID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Invalid grade ID.",
		})
	}

	for i, grade := range Grades {
		if grade.ID == gradeID {
			Grades = append(Grades[:i], Grades[i+1:]...)

			return c.JSON(fiber.Map{
				"data": Grades,
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"message": "Error 400: Grade not found.",
	})
}

// Update an existing grade.
func UpdateGrades(c fiber.Ctx) error {
	var updatedGrade Grade

	gradeID, _ := strconv.Atoi(c.Params("id"))

	// Parse the updated data.
	if err := c.Bind().Body(&updatedGrade); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Error 400: Bad request.",
		})
	}

	for i := 0; i < len(Grades); i++ {
		if gradeID == Grades[i].ID {

			// Update the score only if a new value is provided.
			if updatedGrade.Score != 0 {
				Grades[i].Score = updatedGrade.Score
			}

			return c.Status(200).JSON(fiber.Map{
				"data": updatedGrade,
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"message": "Error 404: Grade not found.",
	})
}

func GetBonus(c fiber.Ctx) error {
	var studentsGrades []Grade
	studentID, _ := strconv.Atoi(c.Params("id"))

	for i := 0; i < len(Grades); i++ {

		if Grades[i].StudentID == studentID {

			studentsGrades = append(studentsGrades, Grades[i])
		}

	}
	return c.JSON(fiber.Map{
		"data": studentsGrades,
	})

}
