package routes

import (
	"mvc-pattern-go/controllers"
	"mvc-pattern-go/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, authCtrl *controllers.AuthController) {

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  true,
			"message": "Server is running 🚀",
		})
	})

	// API group
	api := app.Group("/api")

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/register", authCtrl.Register)
	auth.Post("/login", authCtrl.Login)
	auth.Post("/refresh", authCtrl.Refresh)

	// Protected routes
	protected := api.Group("/auth", middleware.AuthMiddleware())
	protected.Get("/me", authCtrl.Me)
}
