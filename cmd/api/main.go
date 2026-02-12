package main

import (
	"log"
	"os"
	"url-shortener/internal/config"
	"url-shortener/internal/handlers"
	"url-shortener/internal/repository"
	"url-shortener/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using defaults or system envs")
	}

	// Connect to Database
	db := config.ConnectDB()
	defer db.Close()

	// Initialize Schema
	config.InitSchema(db)

	// Dependency Injection
	repo := repository.NewPostgresURLRepository(db)
	service := services.NewURLService(repo)
	handler := handlers.NewURLHandler(service)

	// Fiber App
	app := fiber.New()

	// Middleware
	app.Use(logger.New())
	app.Use(recover.New())

	// Serve Static Files
	app.Static("/", "./public")

	// Routes
	app.Post("/shorten", handler.Shorten)
	app.Get("/:code", handler.Redirect)

	// Start Server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = ":3000"
	}
	log.Fatal(app.Listen(port))
}
