package main

import (
	"log"

	"github.com/Kahono0/romax/engine"
	"github.com/gofiber/fiber/v2"
)

type PlayResponse struct {
	Game *engine.Game `json:"game"`
}

func playHandler(c *fiber.Ctx) error {
	game := engine.GameWithRandomPayLine()
	response := PlayResponse{Game: game}
	return c.JSON(response)
}

func main() {
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Get("/play", playHandler)

	log.Fatal(app.Listen(":3000"))
}
