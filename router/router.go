package router

import (
	"log"
	"service-study-progress/internal/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func Setup() {
	fiber_app := fiber.New(fiber.Config{
		Prefork:       false,
		CaseSensitive: true,
		StrictRouting: true,
		ServerHeader:  "Fiber",
		AppName:       "Study-Progress v1.0.0",
	})
	fiber_app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-Requested-With",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))
	setupRouter(fiber_app)

	log.Fatal(fiber_app.Listen(":3002"))
}
func setupRouter(fiber_app *fiber.App) {
	api := fiber_app.Group("/api")
	api.Get("/progress", handler.UpdateLessonDataByStudent)
}
