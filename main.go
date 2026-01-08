package main

import "github.com/gofiber/fiber/v2"

func main() {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	app.Get("/users", GetUser)
	app.Post("/users", CreateUser)
	app.Get("/users/:id", GetUserById)
	app.Delete("/users/:id", DeleteUser)
	app.Listen(":3000")
}
