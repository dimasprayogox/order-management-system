package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/model"
	"order-management/internal/service"
)

type stubAuthUserRepo struct {
	users map[int64]model.User
}

func (s *stubAuthUserRepo) List(context.Context) ([]model.User, error) {
	return nil, nil
}

func (s *stubAuthUserRepo) GetByID(_ context.Context, id int64) (model.User, error) {
	u, ok := s.users[id]
	if !ok {
		return model.User{}, service.ErrUserNotFound
	}
	return u, nil
}

type stubAuthOrderRepo struct {
	orders map[int64]model.Order
}

func (s *stubAuthOrderRepo) List(context.Context, int, int, string, int64) ([]model.Order, int64, error) {
	return nil, 0, nil
}

func (s *stubAuthOrderRepo) GetByID(_ context.Context, id int64) (model.Order, error) {
	o, ok := s.orders[id]
	if !ok {
		return model.Order{}, service.ErrOrderNotFound
	}
	return o, nil
}

func (s *stubAuthOrderRepo) CreateOrderTx(context.Context, int64, []service.CreateOrderItemInput) (model.Order, error) {
	return model.Order{}, nil
}

func (s *stubAuthOrderRepo) CancelOrderTx(context.Context, int64) (service.CancelOrderResult, error) {
	return service.CancelOrderResult{}, nil
}

func TestAuthAndRoleMiddleware(t *testing.T) {
	userRepo := &stubAuthUserRepo{
		users: map[int64]model.User{
			1: {ID: 1, Name: "admin", Email: "admin@example.com", Role: model.UserRoleAdmin},
			2: {ID: 2, Name: "customer", Email: "customer@example.com", Role: model.UserRoleCustomer},
		},
	}

	app := fiber.New()
	app.Get("/admin-only", RequireAuth(userRepo), RequireRole(model.UserRoleAdmin), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	// Missing X-User-ID -> 401
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/admin-only", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing header status = %d, want 401", resp.StatusCode)
	}

	// Unknown X-User-ID -> 401
	reqUnknown := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	reqUnknown.Header.Set(UserIDHeader, "999")
	resp, err = app.Test(reqUnknown)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unknown user status = %d, want 401", resp.StatusCode)
	}

	// Customer calling admin-only -> 403
	reqCust := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	reqCust.Header.Set(UserIDHeader, "2")
	resp, err = app.Test(reqCust)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("customer status = %d, want 403", resp.StatusCode)
	}

	// Admin calling admin-only -> 200
	reqAdmin := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	reqAdmin.Header.Set(UserIDHeader, "1")
	resp, err = app.Test(reqAdmin)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin status = %d, want 200", resp.StatusCode)
	}
}

func TestOrderOwnershipMiddleware(t *testing.T) {
	userRepo := &stubAuthUserRepo{
		users: map[int64]model.User{
			1: {ID: 1, Name: "admin", Role: model.UserRoleAdmin},
			2: {ID: 2, Name: "custA", Role: model.UserRoleCustomer},
			3: {ID: 3, Name: "custB", Role: model.UserRoleCustomer},
		},
	}
	orderRepo := &stubAuthOrderRepo{
		orders: map[int64]model.Order{
			10: {ID: 10, UserID: 2},
		},
	}

	app := fiber.New()
	app.Get("/orders/:id", RequireAuth(userRepo), RequireOrderOwnership(orderRepo), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	// Customer B accessing Customer A's order -> 403
	reqOther := httptest.NewRequest(http.MethodGet, "/orders/10", nil)
	reqOther.Header.Set(UserIDHeader, "3")
	resp, err := app.Test(reqOther)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("other customer status = %d, want 403", resp.StatusCode)
	}

	// Customer A accessing own order -> 200
	reqOwner := httptest.NewRequest(http.MethodGet, "/orders/10", nil)
	reqOwner.Header.Set(UserIDHeader, "2")
	resp, err = app.Test(reqOwner)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("owner status = %d, want 200", resp.StatusCode)
	}

	// Admin accessing Customer A's order -> 200
	reqAdmin := httptest.NewRequest(http.MethodGet, "/orders/10", nil)
	reqAdmin.Header.Set(UserIDHeader, "1")
	resp, err = app.Test(reqAdmin)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin status = %d, want 200", resp.StatusCode)
	}
}
