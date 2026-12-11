package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/config"
)

func TestRateLimiterBlocksExcessRequests(t *testing.T) {
	app := fiber.New()
	Register(app, config.Config{
		FrontendOrigin:  "http://localhost:5173",
		RateLimitMax:    2,
		RateLimitWindow: time.Minute,
	})
	app.Get("/ping", func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	for i := 1; i <= 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request %d status = %d, want %d", i, resp.StatusCode, http.StatusOK)
		}
		if got := resp.Header.Get("X-RateLimit-Limit"); got != "2" {
			t.Fatalf("request %d X-RateLimit-Limit = %q, want %q", i, got, "2")
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request 3 failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("request 3 status = %d, want %d", resp.StatusCode, http.StatusTooManyRequests)
	}

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode 429 body: %v", err)
	}
	if body.Error.Code != "RATE_LIMIT_EXCEEDED" {
		t.Fatalf("error.code = %q, want %q", body.Error.Code, "RATE_LIMIT_EXCEEDED")
	}
}
