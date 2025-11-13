package auth

import (
    authsvc "github.com/valeai/multitenant-auth-service/internal/services/auth"
)

type AuthHandler struct {
    service *authsvc.AuthService
}

func NewAuthHandler(service *authsvc.AuthService) *AuthHandler {
    return &AuthHandler{service: service}
}

