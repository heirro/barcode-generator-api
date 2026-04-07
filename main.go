package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"barcode-api/handler"
)

func main() {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET",
	}))

	app.Get("/barcode", handler.Barcode)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("barcode-api listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
