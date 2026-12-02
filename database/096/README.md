# Exercise 96: Fiber v3 Web Framework Basics

## Introduction to Fiber v3

**Fiber v3** (`github.com/gofiber/fiber/v3`) is an Express-inspired Go web framework built on `fasthttp`:

- Handlers take `fiber.Ctx` (an interface in v3, rather than `*fiber.Ctx` in v2) and return `error`.
- `c.Context()` returns a standard `context.Context` you can pass directly to database calls.
- `c.Bind().Body(&v)` cleanly binds JSON payloads in v3.

```go
app := fiber.New()
app.Get("/", func(c fiber.Ctx) error {
    return c.SendString("Hello, World!")
})
log.Fatal(app.Listen(":3000"))
```

## Your Task

1. Implement `helloWorld(c fiber.Ctx) error` returning `c.SendString("Hello, World!")`.
2. Register `app.Get("/", helloWorld)` in `setupRoutes`.
3. Run the app and visit `http://localhost:3000/`.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>
