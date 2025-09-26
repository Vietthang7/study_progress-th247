package repo

import (
	"errors"
	"service-study-progress/internal/consts"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"go.elastic.co/apm/v2/model"
)

func GetTokenData(c *fiber.Ctx) (token TokenData, err error) {
	var (
		ok      bool
		user    model.User
		student Student
		roleId  float64
	)

	if roleId, ok = c.Locals("role_id").(float64); !ok {
		return token, errors.New("error get role_id from context")
	} else {
		token.RoleId = int64(roleId)
		switch token.RoleId {
		case consts.Student:
			if student, ok = c.Locals("student").(Student); !ok {
				return token, errors.New("error get student from context")
			} else {
				token.ID = student.ID
				token.CenterId = student.CenterId
				token.BranchId = student.BranchId
				token.FullName = student.FullName
				token.Username = student.Username
				token.StudentType = student.Type
			}
		case consts.Root:

		default:
			if user, ok = c.Locals("user").(model.User); !ok {
				return token, errors.New("error get user from context")
			} else {
				token.ID = user.ID
				token.CenterId = *user.CenterId
				token.BranchId = user.BranchId
				token.FullName = user.FullName
				token.Username = user.Username
				token.Position = user.Position
			}
		}
	}
	token.Raw = c.Locals("user_token").(*jwt.Token).Raw
	return token, nil
}
