package router

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/handler"
	"order-management/internal/middleware"
	"order-management/internal/model"
	"order-management/internal/service"
	"order-management/pkg/response"
)

type stubUserRepo struct {
	users []model.User
}

func (s *stubUserRepo) List(context.Context) ([]model.User, error) {
	return s.users, nil
}

func (s *stubUserRepo) GetByID(_ context.Context, id int64) (model.User, error) {
	for _, u := range s.users {
		if u.ID == id {
			return u, nil
		}
	}
	return model.User{}, service.ErrUserNotFound
}

type stubProductRepo struct {
	products []model.Product
}

func (s *stubProductRepo) List(context.Context, int, int, string) ([]model.Product, int64, error) {
	return s.products, int64(len(s.products)), nil
}

func (s *stubProductRepo) GetByID(context.Context, int64) (model.Product, error) {
	return model.Product{}, service.ErrProductNotFound
}

func (s *stubProductRepo) Create(context.Context, *model.Product) error {
	return nil
}

func (s *stubProductRepo) Update(context.Context, int64, string, *string, int64, int) (model.Product, error) {
	return model.Product{}, service.ErrProductNotFound
}

type stubOrderRepo struct{}

func (s *stubOrderRepo) List(context.Context, int, int, string, int64) ([]model.Order, int64, error) {
	return nil, 0, nil
}

func (s *stubOrderRepo) GetByID(context.Context, int64) (model.Order, error) {
	return model.Order{}, service.ErrOrderNotFound
}

func (s *stubOrderRepo) CreateOrderTx(context.Context, int64, []service.CreateOrderItemInput) (model.Order, error) {
	return model.Order{}, nil
}

func (s *stubOrderRepo) CancelOrderTx(context.Context, int64) (service.CancelOrderResult, error) {
	return service.CancelOrderResult{}, service.ErrOrderNotFound
}

func TestSetupRegistersUsersProductsAndOrdersRoutes(t *testing.T) {
	userRepo := &stubUserRepo{
		users: []model.User{
			{ID: 1, Name: "Dimas", Email: "dimas@example.com", Role: model.UserRoleAdmin},
		},
	}
	userSvc := service.NewUserService(userRepo)
	productSvc := service.NewProductService(&stubProductRepo{
		products: []model.Product{
			{ID: 1, Name: "Keyboard", Price: 150000, Stock: 10},
		},
	})
	orderRepo := &stubOrderRepo{}
	orderSvc := service.NewOrderService(orderRepo)

	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})
	Setup(app, Dependencies{
		PingDB:         func(context.Context) error { return nil },
		UserRepo:       userRepo,
		OrderRepo:      orderRepo,
		UserHandler:    handler.NewUserHandler(userSvc),
		ProductHandler: handler.NewProductHandler(productSvc),
		OrderHandler:   handler.NewOrderHandler(orderSvc),
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set(middleware.UserIDHeader, "1")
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
		t.Fatalf("decode users body: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].Email != "dimas@example.com" || body.Data[0].Role != model.UserRoleAdmin {
		t.Fatalf("unexpected users payload: %+v", body.Data)
	}

	prodReq := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	prodReq.Header.Set(middleware.UserIDHeader, "1")
	prodResp, err := app.Test(prodReq)
	if err != nil {
		t.Fatalf("GET /api/v1/products failed: %v", err)
	}
	defer prodResp.Body.Close()

	if prodResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/products status = %d, want %d", prodResp.StatusCode, http.StatusOK)
	}

	orderReq := httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil)
	orderReq.Header.Set(middleware.UserIDHeader, "1")
	orderResp, err := app.Test(orderReq)
	if err != nil {
		t.Fatalf("GET /api/v1/orders failed: %v", err)
	}
	defer orderResp.Body.Close()

	if orderResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/orders status = %d, want %d", orderResp.StatusCode, http.StatusOK)
	}
}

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
