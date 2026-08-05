package subjects

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// Get all subjects.
func GetSubjects(c fiber.Ctx) error {
	return c.JSON(Subjects)
}

// Get a subject by ID.
func GetSubjectID(c fiber.Ctx) error {
	subjectID, _ := strconv.Atoi(c.Params("id"))

	for i := 0; i < len(Subjects); i++ {
		if Subjects[i].ID == subjectID {
			return c.JSON(fiber.Map{
				"data": Subjects[i],
			})
		}
	}

	return c.Status(400).JSON(fiber.Map{
		"message": "Error 400: Subject not found.",
	})
}

// Add a new subject.
func AddSubjects(c fiber.Ctx) error {
	var newSubject Subject

	// Parse the request body.
	if err := c.Bind().Body(&newSubject); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Invalid request body.",
		})
	}

	Subjects = append(Subjects, newSubject)

	return c.Status(201).JSON(newSubject)
}

// Delete a subject by ID.
func DeleteSubjects(c fiber.Ctx) error {
	subjectID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Error 400: Invalid subject ID.",
		})
	}

	for i, subject := range Subjects {
		if subject.ID == subjectID {
			Subjects = append(Subjects[:i], Subjects[i+1:]...)

			return c.JSON(fiber.Map{
				"data": Subjects,
			})
		}
	}

	return c.Status(400).JSON(fiber.Map{
		"message": "Error 400: Subject not found.",
	})
}

// Update an existing subject.
func UpdateSubjects(c fiber.Ctx) error {
	var updatedSubject Subject

	subjectID, _ := strconv.Atoi(c.Params("id"))

	// Parse the updated data.
	if err := c.Bind().Body(&updatedSubject); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Error 500: Failed to process request.",
		})
	}

	for i := 0; i < len(Subjects); i++ {
		if subjectID == Subjects[i].ID {

			// Update the subject's name if a new value is provided.
			if updatedSubject.Name != "" {
				Subjects[i].Name = updatedSubject.Name
			}
			return c.Status(200).JSON(fiber.Map{
				"data": updatedSubject,
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"message": "Error 404: Subject not found.",
	})
}
