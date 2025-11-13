package routes

import (
    "github.com/gofiber/fiber/v2"
    authHandler "github.com/valeai/multitenant-auth-service/internal/http/handlers/auth"
    authMiddleware "github.com/valeai/multitenant-auth-service/internal/auth"
)

func RegisterAuthRoutes(app *fiber.App, handler *authHandler.AuthHandler, jwtManager *authMiddleware.JWTManager) {
    auth := app.Group("/auth")

    auth.Post("/register", handler.Register)
    auth.Post("/login", handler.Login)

    auth.Get("/me", authMiddleware.AuthMiddleware(jwtManager), handler.GetMe)
}

