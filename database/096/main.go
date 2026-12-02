// Exercise: Fiber v3 Web Framework Basics
// Set up a Fiber v3 application with a single GET "/" route that returns "Hello, World!"
// and listen on ":3000".

package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

func helloWorld(c fiber.Ctx) error {
	// TODO: Return c.SendString("Hello, World!").
	_ = c
	return nil
}

func setupRoutes(app *fiber.App) {
	// TODO: Register app.Get("/", helloWorld).
	_, _ = app, helloWorld
}

func main() {
	app := fiber.New()
	setupRoutes(app)
	log.Fatal(app.Listen(":3000"))
}
