package docs

import "github.com/swaggo/swag"

var SwaggerInfoStub = &swag.Spec{
    Version:     "1.0",
    Title:       "MultiTenant Auth Service API",
    Description: "Backend em Go com Fiber, GORM, PostgreSQL, Redis, RabbitMQ, Swagger, Air e Testes.",
    Host:        "localhost:3000",
    BasePath:    "/",
    Schemes:     []string{"http"},
}
