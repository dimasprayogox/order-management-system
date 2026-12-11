package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"order-management/internal/config"
	"order-management/internal/router"
)

func TestHealthEndpointsReturnHealthyWhenDBReachable(t *testing.T) {
	cfg := config.Config{
		AppPort:         "8080",
		FrontendOrigin:  "http://localhost:5173",
		RateLimitMax:    100,
		RateLimitWindow: time.Minute,
	}
	app := newApp(cfg, router.Dependencies{
		PingDB: func(context.Context) error { return nil },
	})

	for _, path := range []string{"/", "/api/health", "/api/v1/health"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("GET %s failed: %v", path, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusOK)
		}

		var body map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode response for %s: %v", path, err)
		}
		if body["status"] != "healthy" || body["database"] != "healthy" || body["success"] != true {
			t.Fatalf("unexpected health body for %s: %+v", path, body)
		}
	}
}

func TestHealthEndpointReturns503WhenDBUnreachable(t *testing.T) {
	cfg := config.Config{
		AppPort:         "8080",
		FrontendOrigin:  "http://localhost:5173",
		RateLimitMax:    100,
		RateLimitWindow: time.Minute,
	}
	app := newApp(cfg, router.Dependencies{
		PingDB: func(context.Context) error {
			return errors.New("connection refused")
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET /api/health failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusServiceUnavailable)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["status"] != "unhealthy" || body["database"] != "unhealthy" || body["success"] != false {
		t.Fatalf("unexpected unhealthy body: %+v", body)
	}
}

func TestAppRateLimitsRepeatedRequests(t *testing.T) {
	cfg := config.Config{
		AppPort:         "8080",
		FrontendOrigin:  "http://localhost:5173",
		RateLimitMax:    3,
		RateLimitWindow: time.Minute,
	}
	app := newApp(cfg, router.Dependencies{
		PingDB: func(context.Context) error { return nil },
	})

	for i := 1; i <= 3; i++ {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/health", nil))
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request %d status = %d, want 200", i, resp.StatusCode)
		}
	}

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if err != nil {
		t.Fatalf("request 4 failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("request 4 status = %d, want 429", resp.StatusCode)
	}
}
