// Exercise: Fiber v3 Web Framework Basics
// Create a Fiber v3 app, register a GET "/" route, and listen on :3000.

package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

func helloWorld(c fiber.Ctx) error {
	return c.SendString("Hello, World!")
}

func setupRoutes(app *fiber.App) {
	app.Get("/", helloWorld)
}

func main() {
	app := fiber.New()
	setupRoutes(app)
	log.Fatal(app.Listen(":3000"))
}
