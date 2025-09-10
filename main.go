package main

import (
	"log"

	"github.com/Kahono0/romax/engine"
	"github.com/gofiber/fiber/v2"
)

type PlayResponse struct {
	Game *engine.Game `json:"game"`
}

type PlayRequest struct {
	PreviousState *engine.PreviousState `json:"previous_state"`
	Bet           float64               `json:"bet"`
}

func startHandler(c *fiber.Ctx) error {
	prevState := engine.Start()
	return c.JSON(prevState)
}

func playHandler(c *fiber.Ctx) error {
	req := new(PlayRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.PreviousState == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Previous state is required",
		})
	}

	game, err := engine.Play(req.PreviousState, req.Bet)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(PlayResponse{Game: game})
}

func main() {
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Get("/start", startHandler)
	app.Post("/play", playHandler)

	log.Fatal(app.Listen(":3000"))
}
