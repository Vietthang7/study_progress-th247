package middleware

import (
	"service-study-progress/app"
	"service-study-progress/internal/consts"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func AdminAuthentication(c *fiber.Ctx) error {
	return jwtware.New(jwtware.Config{
		SigningKey:   jwtware.SigningKey{Key: []byte(app.Config("SECRET_KEY"))},
		ErrorHandler: handleErrorResponse,
		SuccessHandler: func(c *fiber.Ctx) error {
			return handleCheckAdminClaims(c) // Verify và parse claims
		},
		ContextKey: "user_token", // Lưu token vào context
	})(c)
}
func handleErrorResponse(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusUnauthorized).
		JSON(fiber.Map{"status": false, "message": "Invalid or expired JWT", "error": consts.ERROR_UNAUTHORIZED})
}
func handleCheckAdminClaims(c *fiber.Ctx) error {
	u := c.Locals("user_token").(*jwtware.Token)
	claims := u.Claims.(jwt.MapClaims)
	roleId, ok := claims["role_id"].(float64)
	if !ok || roleId != consts.Student {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"status":  false,
			"message": "Student role required",
		})
	}

	// Set student info vào context
	c.Locals("student_id", claims["user_id"])
	c.Locals("center_id", claims["site_id"])
	return c.Next()
}
