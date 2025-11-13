package middleware

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func Recovery(log *logrus.Logger) fiber.Handler {
	return func(c *fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				log.WithField("panic", r).Error("panic recovered")
				_ = c.Status(http.StatusInternalServerError).JSON(fiber.Map{
					"status": "error",
				})
			}
		}()
		return c.Next()
	}
}