package main

import (
    "fmt"
    "log"

    "github.com/gofiber/fiber/v2"
    fiberSwagger "github.com/gofiber/swagger"

    _ "github.com/valeai/multitenant-auth-service/internal/docs"

    "github.com/valeai/multitenant-auth-service/internal/config"
    authclerk "github.com/valeai/multitenant-auth-service/internal/auth/clerk"
    coreauth "github.com/valeai/multitenant-auth-service/internal/auth"
    "github.com/valeai/multitenant-auth-service/internal/http/middleware"
    mw "github.com/valeai/multitenant-auth-service/internal/http/middleware"
    "github.com/valeai/multitenant-auth-service/internal/http/routes"
    adminroutes "github.com/valeai/multitenant-auth-service/internal/http/routes"
    adminhandlers "github.com/valeai/multitenant-auth-service/internal/http/handlers"
    apiroutes "github.com/valeai/multitenant-auth-service/internal/routes"
    authhandlers "github.com/valeai/multitenant-auth-service/internal/http/handlers/auth"
    "github.com/valeai/multitenant-auth-service/internal/logger"
    pg "github.com/valeai/multitenant-auth-service/internal/adapter/postgres"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    "github.com/valeai/multitenant-auth-service/internal/models"
    pgrbac "github.com/valeai/multitenant-auth-service/internal/repository/postgres/rbac"
    "github.com/valeai/multitenant-auth-service/internal/db"
    repoAuth "github.com/valeai/multitenant-auth-service/internal/repository/auth"
    pgAuth "github.com/valeai/multitenant-auth-service/internal/repository/postgres/auth"
    authsvc "github.com/valeai/multitenant-auth-service/internal/services/auth"
    rbacsvc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
    "github.com/valeai/multitenant-auth-service/internal/seeds"
    "github.com/valeai/multitenant-auth-service/internal/server"
    "os"
    "time"
)

// @title MultiTenant Auth Service API
// @version 1.0
// @description Backend em Go com Fiber, GORM, PostgreSQL, Redis, RabbitMQ, Swagger, Air e Testes.
//
// @host localhost:3000
// @BasePath /

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logr := logger.New()

	srv := server.New(logr)

	app := srv.App

	// Middlewares
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(logr))
	app.Use(middleware.Recovery(logr))

    app.Get("/docs/*", fiberSwagger.New())

    routes.RegisterRoutes(app, routes.DefaultHealthChecker{})

    gdb, err := db.ConnectPostgres(cfg)
    if err != nil {
        logr.Fatalf("db connection failed: %v", err)
    }
    _ = gdb.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error
    _ = gdb.Exec(`CREATE EXTENSION IF NOT EXISTS "pgcrypto";`).Error
    if err := gdb.AutoMigrate(
        &domain.User{},
        &domain.Organization{},
        &domain.Permission{},
        &domain.Role{},
        &domain.RolePermission{},
        &domain.OrganizationMembership{},
        &models.User{},
    ); err != nil {
        logr.Fatalf("auto migrate failed: %v", err)
    }
    factory := pg.NewPGFactory(gdb)
    if err := seeds.RunAll(
        seeds.NewPermissionSeeder(factory.Permission()),
        seeds.NewRoleSeeder(factory.Role()),
        seeds.NewRolePermissionSeeder(factory.Role(), factory.Permission()),
        seeds.NewDevSeeder(factory.User(), factory.Organization(), factory.Membership(), factory.Role()),
    ); err != nil {
        logr.Fatalf("seeds failed: %v", err)
    }

    clerkProvider, err := authclerk.NewClerkAuthProvider()
    if err != nil {
        logr.Fatalf("clerk provider init failed: %v", err)
    }
    clerkMw := mw.NewClerkAuthMiddleware(clerkProvider.Validator)

    app.Get("/me", clerkMw.RequireAuthenticatedUser(), func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"status": "ok"})
    })

    userAuthRepo := pgAuth.NewPostgresUserAuthRepository(gdb)
    passResetRepo := pgAuth.NewPostgresPasswordResetRepository(gdb)
    authGroup := repoAuth.AuthRepositoryGroup{User: userAuthRepo, PasswordReset: passResetRepo}
    jwtManager := coreauth.NewJWTManager(os.Getenv("JWT_SECRET"), time.Hour*24)
    authService := authsvc.NewAuthService(authGroup, jwtManager)
    authHandler := authhandlers.NewAuthHandler(authService)
    apiroutes.RegisterAuthRoutes(app, authHandler, jwtManager)

    // Admin RBAC routes
    permRepo := pgrbac.NewPermissionRepo(gdb)
    roleRepo := pgrbac.NewRoleRepo(gdb)
    grantRepo := pgrbac.NewGrantRepo(gdb)
    orgRepo := pgrbac.NewPostgresOrgRBACRepository(gdb)
    permService := rbacsvc.NewPermissionService(permRepo)
    roleService := rbacsvc.NewRoleService(roleRepo)
    accessService := rbacsvc.NewAccessControlService(grantRepo, roleRepo, permRepo, orgRepo)
    adminHandler := adminhandlers.NewAdminRBACHandler(roleService, permService, accessService)
    protected := app.Group("/", coreauth.AuthMiddleware(jwtManager))
    adminroutes.RegisterAdminRBACRoutes(protected, adminHandler, accessService)

	addr := fmt.Sprintf(":%s", cfg.AppPort)
	if err := app.Listen(addr); err != nil {
		logr.Fatalf("server failed to start: %v", err)
	}
}
