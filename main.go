package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"

	"barcode-api/handler"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	app := fiber.New(fiber.Config{
		ProxyHeader: "X-Real-IP",
	})

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET",
	}))

	app.Get("/api/:method/:data", handler.Barcode)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("barcode-api listening on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}
