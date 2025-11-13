package clerk

import (
    "os"

    "github.com/valeai/multitenant-auth-service/internal/http/middleware/rbac"
)

type ClerkAuthProvider struct {
    Validator rbac.TokenValidator
}

type simpleValidator struct{}

func (simpleValidator) Validate(token string) (*rbac.Claims, error) {
    return &rbac.Claims{Subject: token}, nil
}

func NewClerkAuthProvider() (*ClerkAuthProvider, error) {
    _ = os.Getenv("CLERK_JWT_ISSUER")
    _ = os.Getenv("CLERK_JWT_AUDIENCE")

    v := simpleValidator{}
    return &ClerkAuthProvider{Validator: v}, nil
}

