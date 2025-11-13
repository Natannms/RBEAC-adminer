package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type Server struct {
	App    *fiber.App
	Logger *logrus.Logger
}

func New(log *logrus.Logger) *Server {
	app := fiber.New()
	return &Server{
		App:    app,
		Logger: log,
	}
}