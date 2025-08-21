package routes

import (
	"github.com/gofiber/fiber/v2"
	"go-resto/internal/handlers"
	"go-resto/internal/middleware"
)

// SetupRoutes mendaftarkan semua endpoint
func SetupRoutes(app *fiber.App) {
	// public
	app.Post("/login", handlers.Login)
	app.Post("/register", handlers.Register)

	// protected
	menu := app.Group("/menu", middleware.JWTMiddleware())
	menu.Post("/", handlers.CreateMenu)
	menu.Get("/", handlers.GetMenus)
	menu.Get("/:id", handlers.GetMenu)
	menu.Put("/:id", handlers.UpdateMenu)
	menu.Delete("/:id", handlers.DeleteMenu)
}


