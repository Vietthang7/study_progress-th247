package router

import (
	mainapp "service-study-progress/app"
	"service-study-progress/internal/handler"
	"service-study-progress/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func Setup() {
	app := fiber.New(fiber.Config{
		// Prefork: true,
	})
	app.Use(cors.New())
	setupRouter(app)

	port := mainapp.Config("WEB_PORT")
	if len(port) == 0 {
		port = "4000"
	}
	_ = app.Listen(":" + port)
}
func setupRouter(fiber_app *fiber.App) {
	api := fiber_app.Group("/api")
	api.Post("/flush-message-kafka", middleware.ValidateStudentToken(), handler.FlushMessageKafka)
}
