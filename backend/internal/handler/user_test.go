package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/model"
	"order-management/internal/service"
	"order-management/pkg/response"
)

type stubUserRepository struct {
	users []model.User
	err   error
}

func (s *stubUserRepository) List(context.Context) ([]model.User, error) {
	return s.users, s.err
}

func (s *stubUserRepository) GetByID(_ context.Context, id int64) (model.User, error) {
	if s.err != nil {
		return model.User{}, s.err
	}
	for _, u := range s.users {
		if u.ID == id {
			return u, nil
		}
	}
	return model.User{}, service.ErrUserNotFound
}

func TestUserHandlerListSuccess(t *testing.T) {
	svc := service.NewUserService(&stubUserRepository{
		users: []model.User{
			{ID: 1, Name: "Dimas", Email: "dimas@example.com", Role: model.UserRoleAdmin},
			{ID: 2, Name: "Andi", Email: "andi@example.com", Role: model.UserRoleCustomer},
		},
	})
	h := NewUserHandler(svc)

	app := fiber.New()
	app.Get("/api/v1/users", h.List)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET /api/v1/users failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var body struct {
		Data []service.UserItem `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Data) != 2 {
		t.Fatalf("expected 2 users, got %d", len(body.Data))
	}
	if body.Data[0].Name != "Dimas" || body.Data[0].Role != model.UserRoleAdmin || body.Data[1].Name != "Andi" || body.Data[1].Role != model.UserRoleCustomer {
		t.Fatalf("unexpected users payload: %+v", body.Data)
	}
}

func TestUserHandlerListHidesDatabaseError(t *testing.T) {
	svc := service.NewUserService(&stubUserRepository{
		err: errors.New("pq: connection reset by peer"),
	})
	h := NewUserHandler(svc)

	app := fiber.New()
	app.Get("/api/v1/users", h.List)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET /api/v1/users failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}

	var errBody response.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if errBody.Error.Code != "INTERNAL_SERVER_ERROR" || errBody.Error.Message != "Failed to retrieve users" {
		t.Fatalf("unexpected error payload: %+v", errBody)
	}
}
