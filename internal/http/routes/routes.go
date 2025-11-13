package routes

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/gofiber/swagger"
)

type HealthChecker interface {
	Healthy() bool
}

type DefaultHealthChecker struct{}

func (DefaultHealthChecker) Healthy() bool { return true }

func RegisterRoutes(app *fiber.App, hc HealthChecker) {
	// Health route
	app.Get("/health", func(c *fiber.Ctx) error {
		if !hc.Healthy() {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"status": "error",
			})
		}
		return c.Status(http.StatusOK).JSON(fiber.Map{
			"status": "ok",
		})
	})

	// Swagger UI route
	app.Get("/swagger/*", fiberSwagger.New())
}