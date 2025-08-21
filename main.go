package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go-resto/database"
	"go-resto/internal/routes"
)

func main() {
	// load .env (optional, kalau ada file .env di lokal)
	_ = godotenv.Load()

	// koneksi ke database
	database.Connect()

	app := fiber.New()

	// route default
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "HELLO, WELCOME TO OUR RESTAURANT"})
	})

	// route tambahan dari internal/routes
	routes.SetupRoutes(app)

	// ambil PORT dari environment (Render bakal kasih otomatis)
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // default kalau dijalankan di lokal
	}

	log.Printf("Server running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
