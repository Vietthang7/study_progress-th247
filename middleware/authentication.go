package middleware

import (
	"service-study-progress/app"
	"service-study-progress/internal/consts"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func ValidateStudentToken() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(app.Config("JWT_SECRET"))},
		SuccessHandler: func(c *fiber.Ctx) error {
			u := c.Locals("user").(*jwt.Token)
			claims := u.Claims.(jwt.MapClaims)
			// Validate student role
			if roleId, ok := claims["role_id"].(float64); !ok || roleId != consts.Student {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error": "Student role required",
				})
			}
			user_id, ok := claims["user_id"].(string)
			if !ok {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error": "user_id  required",
				})
			}
			c.Locals("student_id", user_id)
			return c.Next()
		},
	})
}
