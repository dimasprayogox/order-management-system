package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/model"
	"order-management/internal/service"
	"order-management/pkg/response"
)

type stubOrderRepository struct {
	users    map[int64]model.User
	products map[int64]model.Product
	orders   map[int64]model.Order
	nextID   int64
	err      error
}

func newStubOrderRepository() *stubOrderRepository {
	return &stubOrderRepository{
		users: map[int64]model.User{
			1: {ID: 1, Name: "Dimas", Email: "dimas@example.com"},
		},
		products: map[int64]model.Product{
			1: {ID: 1, Name: "Keyboard", Price: 150000, Stock: 5},
			2: {ID: 2, Name: "Mouse", Price: 75000, Stock: 2},
		},
		orders: make(map[int64]model.Order),
	}
}

func (s *stubOrderRepository) List(_ context.Context, _, _ int, status string, userID int64) ([]model.Order, int64, error) {
	if s.err != nil {
		return nil, 0, s.err
	}
	var out []model.Order
	for _, o := range s.orders {
		if status != "" && o.Status != status {
			continue
		}
		if userID > 0 && o.UserID != userID {
			continue
		}
		out = append(out, o)
	}
	return out, int64(len(out)), nil
}

func (s *stubOrderRepository) GetByID(_ context.Context, id int64) (model.Order, error) {
	if s.err != nil {
		return model.Order{}, s.err
	}
	o, ok := s.orders[id]
	if !ok {
		return model.Order{}, service.ErrOrderNotFound
	}
	return o, nil
}

func (s *stubOrderRepository) CreateOrderTx(_ context.Context, userID int64, items []service.CreateOrderItemInput) (model.Order, error) {
	if s.err != nil {
		return model.Order{}, s.err
	}
	user, ok := s.users[userID]
	if !ok {
		return model.Order{}, service.ErrUserNotFound
	}

	for _, item := range items {
		p, ok := s.products[item.ProductID]
		if !ok {
			return model.Order{}, &service.ProductNotFoundInOrderError{ProductID: item.ProductID}
		}
		if p.Stock < item.Quantity {
			return model.Order{}, &service.InsufficientStockError{
				ProductID:         p.ID,
				ProductName:       p.Name,
				AvailableStock:    p.Stock,
				RequestedQuantity: item.Quantity,
			}
		}
	}

	s.nextID++
	now := time.Now().UTC()
	var total int64
	orderItems := make([]model.OrderItem, 0, len(items))
	for _, item := range items {
		p := s.products[item.ProductID]
		p.Stock -= item.Quantity
		s.products[item.ProductID] = p

		subtotal := p.Price * int64(item.Quantity)
		total += subtotal
		orderItems = append(orderItems, model.OrderItem{
			OrderID:     s.nextID,
			ProductID:   p.ID,
			ProductName: p.Name,
			UnitPrice:   p.Price,
			Quantity:    item.Quantity,
			Subtotal:    subtotal,
		})
	}

	order := model.Order{
		ID:          s.nextID,
		OrderNumber: fmt.Sprintf("ORD-%s-%04d", now.Format("20060102"), s.nextID),
		UserID:      user.ID,
		User:        &user,
		Status:      model.OrderStatusCompleted,
		TotalAmount: total,
		Items:       orderItems,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.orders[order.ID] = order
	return order, nil
}

func (s *stubOrderRepository) CancelOrderTx(_ context.Context, orderID int64) (service.CancelOrderResult, error) {
	if s.err != nil {
		return service.CancelOrderResult{}, s.err
	}
	order, ok := s.orders[orderID]
	if !ok {
		return service.CancelOrderResult{}, service.ErrOrderNotFound
	}
	if order.Status == model.OrderStatusCancelled {
		return service.CancelOrderResult{
			ID:               order.ID,
			Status:           order.Status,
			CancelledAt:      order.CancelledAt,
			AlreadyCancelled: true,
		}, nil
	}

	now := time.Now().UTC()
	order.Status = model.OrderStatusCancelled
	order.CancelledAt = &now
	s.orders[order.ID] = order

	for _, item := range order.Items {
		p := s.products[item.ProductID]
		p.Stock += item.Quantity
		s.products[item.ProductID] = p
	}

	return service.CancelOrderResult{
		ID:               order.ID,
		Status:           model.OrderStatusCancelled,
		CancelledAt:      &now,
		AlreadyCancelled: false,
	}, nil
}

func newTestOrderApp(repo service.OrderRepository) *fiber.App {
	h := NewOrderHandler(service.NewOrderService(repo))
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("currentUser", model.User{
			ID:    1,
			Name:  "Customer",
			Email: "customer@example.com",
			Role:  model.UserRoleCustomer,
		})
		return c.Next()
	})
	app.Get("/api/v1/orders", h.List)
	app.Post("/api/v1/orders", h.Create)
	app.Get("/api/v1/orders/:id", h.GetByID)
	app.Post("/api/v1/orders/:id/cancel", h.Cancel)
	return app
}

func TestOrderHandlerLifecycleAndIdempotentCancel(t *testing.T) {
	repo := newStubOrderRepository()
	app := newTestOrderApp(repo)

	// Create order
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewBufferString(`{
		"user_id": 1,
		"items": [
			{"product_id": 1, "quantity": 2},
			{"product_id": 2, "quantity": 1}
		]
	}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("POST /orders failed: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /orders status = %d, want 201", resp.StatusCode)
	}
	resp.Body.Close()

	// List orders
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/orders?status=COMPLETED&user_id=1", nil))
	if err != nil {
		t.Fatalf("GET /orders failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /orders status = %d, want 200", resp.StatusCode)
	}
	var listBody response.PaginatedResponse
	if err := json.NewDecoder(resp.Body).Decode(&listBody); err != nil {
		t.Fatalf("decode GET /orders body: %v", err)
	}
	resp.Body.Close()
	if listBody.Meta.Page != 1 || listBody.Meta.Limit != 10 || listBody.Meta.Total != 1 || listBody.Meta.TotalPages != 1 {
		t.Fatalf("unexpected pagination meta: %+v", listBody.Meta)
	}

	// Get order detail
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/orders/1", nil))
	if err != nil {
		t.Fatalf("GET /orders/1 failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /orders/1 status = %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()

	// First cancel
	resp, err = app.Test(httptest.NewRequest(http.MethodPost, "/api/v1/orders/1/cancel", nil))
	if err != nil {
		t.Fatalf("POST /orders/1/cancel failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first cancel status = %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()
	if repo.products[1].Stock != 5 || repo.products[2].Stock != 2 {
		t.Fatalf("stock not restored after cancel: p1=%d p2=%d", repo.products[1].Stock, repo.products[2].Stock)
	}

	// Second cancel (idempotent)
	resp, err = app.Test(httptest.NewRequest(http.MethodPost, "/api/v1/orders/1/cancel", nil))
	if err != nil {
		t.Fatalf("second cancel failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("second cancel status = %d, want 200", resp.StatusCode)
	}
	var cancelBody response.SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&cancelBody); err != nil {
		t.Fatalf("decode second cancel body: %v", err)
	}
	if cancelBody.Message != "Order is already cancelled" {
		t.Fatalf("unexpected second cancel message: %q", cancelBody.Message)
	}
	if repo.products[1].Stock != 5 || repo.products[2].Stock != 2 {
		t.Fatalf("stock restored twice! p1=%d p2=%d", repo.products[1].Stock, repo.products[2].Stock)
	}
}

func TestOrderHandlerErrorResponses(t *testing.T) {
	app := newTestOrderApp(newStubOrderRepository())

	// Non-integer quantity
	nonIntReq := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewBufferString(`{"user_id":1,"items":[{"product_id":1,"quantity":1.5}]}`))
	nonIntReq.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(nonIntReq)
	if err != nil {
		t.Fatalf("POST non-integer quantity failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("non-integer quantity status = %d, want 400", resp.StatusCode)
	}
	resp.Body.Close()

	// Insufficient stock -> 409 Conflict with INSUFFICIENT_STOCK
	stockReq := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewBufferString(`{"user_id":1,"items":[{"product_id":1,"quantity":99}]}`))
	stockReq.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(stockReq)
	if err != nil {
		t.Fatalf("POST insufficient stock failed: %v", err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("insufficient stock status = %d, want 409", resp.StatusCode)
	}
	var errBody response.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode 409 body: %v", err)
	}
	resp.Body.Close()
	if errBody.Error.Code != "INSUFFICIENT_STOCK" {
		t.Fatalf("error.code = %q, want INSUFFICIENT_STOCK", errBody.Error.Code)
	}

	// Cancel nonexistent order -> 404
	resp, err = app.Test(httptest.NewRequest(http.MethodPost, "/api/v1/orders/999/cancel", nil))
	if err != nil {
		t.Fatalf("POST cancel 999 failed: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("cancel missing order status = %d, want 404", resp.StatusCode)
	}
	resp.Body.Close()

	// Internal DB error -> 500 without leaking SQL error
	errApp := newTestOrderApp(&stubOrderRepository{err: errors.New("pq: deadlock detected")})
	resp, err = errApp.Test(httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil))
	if err != nil {
		t.Fatalf("GET /orders error case failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("db error status = %d, want 500", resp.StatusCode)
	}
}
