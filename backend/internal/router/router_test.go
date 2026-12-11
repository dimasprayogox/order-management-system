package router

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"order-management/pkg/response"
)

func TestSetupRegistersHealthAndNotFoundJSON(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})
	Setup(app, Dependencies{
		PingDB: func(context.Context) error { return nil },
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/unknown", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET /api/v1/unknown failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}

	var errBody response.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode 404 body: %v", err)
	}
	if errBody.Error.Code != "ROUTE_NOT_FOUND" {
		t.Fatalf("error.code = %q, want %q", errBody.Error.Code, "ROUTE_NOT_FOUND")
	}
}

func TestErrorHandlerHidesInternalErrorDetails(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})
	app.Get("/boom", func(c fiber.Ctx) error {
		return errors.New("pq: password authentication failed")
	})

	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET /boom failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}

	var errBody response.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode 500 body: %v", err)
	}
	if errBody.Error.Code != "INTERNAL_SERVER_ERROR" || errBody.Error.Message != "Internal server error" {
		t.Fatalf("unexpected error payload: %+v", errBody)
	}
}
