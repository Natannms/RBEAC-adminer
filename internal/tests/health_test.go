package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"

	"github.com/valeai/multitenant-auth-service/internal/http/middleware"
	"github.com/valeai/multitenant-auth-service/internal/http/routes"
	"github.com/valeai/multitenant-auth-service/internal/logger"
)

type mockHealthChecker struct{ ok bool }

func (m mockHealthChecker) Healthy() bool { return m.ok }

func newTestApp() *fiber.App {
	logr := logger.New()
	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(logr))
	app.Use(middleware.Recovery(logr))
	return app
}

func TestHealthSuccess(t *testing.T) {
	app := newTestApp()
	routes.RegisterRoutes(app, mockHealthChecker{ok: true})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	// Read body
	var buf = make([]byte, resp.ContentLength)
	_, _ = resp.Body.Read(buf)
	assert.Equal(t, `{"status":"ok"}`, string(buf))
}

func TestHealthFailure(t *testing.T) {
	app := newTestApp()
	routes.RegisterRoutes(app, mockHealthChecker{ok: false})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}