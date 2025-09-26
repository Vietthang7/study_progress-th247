package handler

import (
	"service-study-progress/internal/consts"
	"service-study-progress/internal/repo"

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

func UpdateLessonDataByStudent(c *fiber.Ctx) error {
	// Kiểm tra quyền truy cập và phân tích body
	tokenData, err := repo.GetTokenData(c)
	if err != nil || tokenData.RoleId != consts.Student {
		return ResponseError(c, fiber.StatusForbidden, "invalid", consts.ERROR_PERMISSION_DENIED)
	}
	var input InputStudyProgress
	if err := c.BodyParser(&input); err != nil {
		return ResponseError(c, fiber.StatusBadRequest, consts.InvalidInput, consts.InvalidReqInput)
	}
	studyProducer := producer.GetInstance()
	if err := studyProducer.AddProgress(
		tokenData.ID,
		input.ClassId,
		input.LessonDataId,
		input.Progress,
		input.Completed,
	); err != nil {
		logrus.Error(err)
		return ResponseError(c, fiber.StatusInternalServerError, "update failed", consts.UpdateFail)
	}

	return ResponseSuccess(c, fiber.StatusOK, consts.UpdateSuccess, nil)
}
