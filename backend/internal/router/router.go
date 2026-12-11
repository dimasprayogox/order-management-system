package router

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/handler"
	"order-management/pkg/response"
)

// Dependencies holds the handlers and infrastructure callbacks wired into the router.
type Dependencies struct {
	PingDB      func(context.Context) error
	UserHandler *handler.UserHandler
}

// Setup registers health endpoints, API route groups, and the 404 fallback handler.
func Setup(app *fiber.App, deps Dependencies) {
	healthHandler := makeHealthHandler(deps.PingDB)

	app.Get("/", healthHandler)
	app.Get("/api/health", healthHandler)

	v1 := app.Group("/api/v1")
	v1.Get("/health", healthHandler)
	if deps.UserHandler != nil {
		v1.Get("/users", deps.UserHandler.List)
	}

	app.Use(func(c fiber.Ctx) error {
		return response.NotFound(c, "ROUTE_NOT_FOUND", "Endpoint not found")
	})
}

// ErrorHandler ensures unhandled Fiber or application errors return consistent JSON without leaking internals.
func ErrorHandler(c fiber.Ctx, err error) error {
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return response.Error(c, fiberErr.Code, statusToCode(fiberErr.Code), fiberErr.Message, nil)
	}

	log.Printf("[ERROR] unhandled error on %s %s: %v", c.Method(), c.Path(), err)
	return response.InternalError(c, "Internal server error")
}

func makeHealthHandler(pingFn func(context.Context) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		now := time.Now().UTC().Format(time.RFC3339)

		if pingFn != nil {
			pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
			defer cancel()

			if err := pingFn(pingCtx); err != nil {
				log.Printf("[ERROR] health check failed: %v", err)
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
					"success":   false,
					"status":    "unhealthy",
					"database":  "unhealthy",
					"message":   "Database is unavailable",
					"timestamp": now,
				})
			}
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success":   true,
			"status":    "healthy",
			"database":  "healthy",
			"message":   "Order Management API is healthy",
			"timestamp": now,
		})
	}
}

func statusToCode(status int) string {
	switch status {
	case fiber.StatusBadRequest:
		return "BAD_REQUEST"
	case fiber.StatusNotFound:
		return "NOT_FOUND"
	case fiber.StatusMethodNotAllowed:
		return "METHOD_NOT_ALLOWED"
	case fiber.StatusConflict:
		return "CONFLICT"
	case fiber.StatusTooManyRequests:
		return "RATE_LIMIT_EXCEEDED"
	default:
		return "REQUEST_ERROR"
	}
}
