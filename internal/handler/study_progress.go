package handler

import (
	"service-study-progress/internal/consts"
	"service-study-progress/internal/producer"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type InputStudyProgress struct {
	Save         bool      `json:"save"`
	ClassId      uuid.UUID `json:"class_id"`
	LessonDataId uuid.UUID `json:"lesson-data_id"`
	Progress     float64   `json:"progress"`
	Completed    bool      `json:"completed"`
	StudentID    uuid.UUID `json:"-"`
	CenterID     uuid.UUID `json:"-"`
}

func FlushMessageKafka(c *fiber.Ctx) error {
	studentIDStr, ok := c.Locals("student_id").(string)
	if !ok {
		logrus.Error("student_id not found or invalid type")
		return ResponseError(c, fiber.StatusBadRequest, "invalid student_id", "Student ID not found")
	}
	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		logrus.Error("Invalid student_id format:", err)
		return ResponseError(c, fiber.StatusBadRequest, "invalid student_id", "Invalid student ID format")
	}
	var input InputStudyProgress
	if err := c.BodyParser(&input); err != nil {
		return ResponseError(c, fiber.StatusBadRequest, consts.InvalidInput, consts.InvalidReqInput)
	}
	studyProducer := producer.GetInstance()
	if err := studyProducer.AddProgress(
		studentID,
		input.ClassId,
		input.LessonDataId,
		input.Progress,
		input.Completed,
	); err != nil {
		logrus.Error(err)
		return nil
	}

	return ResponseSuccess(c, fiber.StatusOK, consts.UpdateSuccess, nil)
}
