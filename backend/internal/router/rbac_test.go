package router

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/handler"
	"order-management/internal/middleware"
	"order-management/internal/model"
	"order-management/internal/service"
)

type rbacStore struct {
	users       map[int64]model.User
	products    map[int64]model.Product
	orders      map[int64]model.Order
	nextProdID  int64
	nextOrderID int64
}

func newRBACStore() *rbacStore {
	return &rbacStore{
		users: map[int64]model.User{
			1: {ID: 1, Name: "admin", Email: "admin@example.com", Role: model.UserRoleAdmin},
			2: {ID: 2, Name: "customer", Email: "customer@example.com", Role: model.UserRoleCustomer},
			3: {ID: 3, Name: "customer2", Email: "customer2@example.com", Role: model.UserRoleCustomer},
		},
		products: map[int64]model.Product{
			1: {ID: 1, Name: "Keyboard", Price: 150000, Stock: 10},
		},
		orders:      make(map[int64]model.Order),
		nextProdID:  2,
		nextOrderID: 1,
	}
}

func (s *rbacStore) List(context.Context) ([]model.User, error) {
	out := make([]model.User, 0, len(s.users))
	for _, u := range s.users {
		out = append(out, u)
	}
	return out, nil
}

func (s *rbacStore) GetByID(_ context.Context, id int64) (model.User, error) {
	u, ok := s.users[id]
	if !ok {
		return model.User{}, service.ErrUserNotFound
	}
	return u, nil
}

type rbacProductRepo struct{ store *rbacStore }

func (r *rbacProductRepo) List(_ context.Context, page, limit int, search string) ([]model.Product, int64, error) {
	out := make([]model.Product, 0, len(r.store.products))
	for _, p := range r.store.products {
		if search == "" || strings.Contains(strings.ToLower(p.Name), strings.ToLower(search)) {
			out = append(out, p)
		}
	}
	return out, int64(len(out)), nil
}

func (r *rbacProductRepo) GetByID(_ context.Context, id int64) (model.Product, error) {
	p, ok := r.store.products[id]
	if !ok {
		return model.Product{}, service.ErrProductNotFound
	}
	return p, nil
}

func (r *rbacProductRepo) Create(_ context.Context, p *model.Product) error {
	p.ID = r.store.nextProdID
	r.store.nextProdID++
	r.store.products[p.ID] = *p
	return nil
}

func (r *rbacProductRepo) Update(_ context.Context, id int64, name string, description *string, price int64, stock int) (model.Product, error) {
	p, ok := r.store.products[id]
	if !ok {
		return model.Product{}, service.ErrProductNotFound
	}
	p.Name = name
	p.Description = description
	p.Price = price
	p.Stock = stock
	r.store.products[id] = p
	return p, nil
}

type rbacOrderRepo struct{ store *rbacStore }

func (r *rbacOrderRepo) List(_ context.Context, page, limit int, status string, userID int64) ([]model.Order, int64, error) {
	out := make([]model.Order, 0)
	for _, o := range r.store.orders {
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

func (r *rbacOrderRepo) GetByID(_ context.Context, id int64) (model.Order, error) {
	o, ok := r.store.orders[id]
	if !ok {
		return model.Order{}, service.ErrOrderNotFound
	}
	return o, nil
}

func (r *rbacOrderRepo) CreateOrderTx(_ context.Context, userID int64, items []service.CreateOrderItemInput) (model.Order, error) {
	user, ok := r.store.users[userID]
	if !ok {
		return model.Order{}, service.ErrUserNotFound
	}
	now := time.Now().UTC()
	var total int64
	orderItems := make([]model.OrderItem, 0, len(items))
	for _, item := range items {
		p, ok := r.store.products[item.ProductID]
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
		p.Stock -= item.Quantity
		r.store.products[p.ID] = p
		sub := p.Price * int64(item.Quantity)
		total += sub
		orderItems = append(orderItems, model.OrderItem{
			ProductID:   p.ID,
			ProductName: p.Name,
			UnitPrice:   p.Price,
			Quantity:    item.Quantity,
			Subtotal:    sub,
		})
	}
	id := r.store.nextOrderID
	r.store.nextOrderID++
	order := model.Order{
		ID:          id,
		OrderNumber: fmt.Sprintf("ORD-TEST-%04d", id),
		UserID:      userID,
		User:        &user,
		Items:       orderItems,
		TotalAmount: total,
		Status:      model.OrderStatusCompleted,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	r.store.orders[id] = order
	return order, nil
}

func (r *rbacOrderRepo) CancelOrderTx(_ context.Context, orderID int64) (service.CancelOrderResult, error) {
	order, ok := r.store.orders[orderID]
	if !ok {
		return service.CancelOrderResult{}, service.ErrOrderNotFound
	}
	if order.Status == model.OrderStatusCancelled {
		return service.CancelOrderResult{
			ID:               order.ID,
			Status:           model.OrderStatusCancelled,
			CancelledAt:      order.CancelledAt,
			AlreadyCancelled: true,
		}, nil
	}
	now := time.Now().UTC()
	order.Status = model.OrderStatusCancelled
	order.CancelledAt = &now
	r.store.orders[orderID] = order
	for _, item := range order.Items {
		p := r.store.products[item.ProductID]
		p.Stock += item.Quantity
		r.store.products[item.ProductID] = p
	}
	return service.CancelOrderResult{
		ID:          order.ID,
		Status:      model.OrderStatusCancelled,
		CancelledAt: &now,
	}, nil
}

func setupRBACTestApp(store *rbacStore) *fiber.App {
	orderRepo := &rbacOrderRepo{store: store}
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
	Setup(app, Dependencies{
		PingDB:         func(context.Context) error { return nil },
		UserRepo:       store,
		OrderRepo:      orderRepo,
		UserHandler:    handler.NewUserHandler(service.NewUserService(store)),
		ProductHandler: handler.NewProductHandler(service.NewProductService(&rbacProductRepo{store: store})),
		OrderHandler:   handler.NewOrderHandler(service.NewOrderService(orderRepo)),
	})
	return app
}

func doReq(t *testing.T, app *fiber.App, method, path, userID, body string) *http.Response {
	t.Helper()
	var buf *bytes.Buffer
	if body != "" {
		buf = bytes.NewBufferString(body)
	} else {
		buf = &bytes.Buffer{}
	}
	req := httptest.NewRequest(method, path, buf)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if userID != "" {
		req.Header.Set(middleware.UserIDHeader, userID)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	return resp
}

func TestRBACAuthorizationMatrixAndStockIntegrity(t *testing.T) {
	store := newRBACStore()
	app := setupRBACTestApp(store)

	// 11. Request without identity returns 401
	resp := doReq(t, app, http.MethodGet, "/api/v1/products", "", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET /products = %d, want 401", resp.StatusCode)
	}

	// 12. Customer cannot access GET /users (403)
	resp = doReq(t, app, http.MethodGet, "/api/v1/users", "2", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("customer GET /users = %d, want 403", resp.StatusCode)
	}

	// 1. Admin can create product (201)
	resp = doReq(t, app, http.MethodPost, "/api/v1/products", "1", `{"name":"Webcam","price":350000,"stock":5}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("admin POST /products = %d, want 201", resp.StatusCode)
	}

	// 2. Customer cannot create product (403)
	resp = doReq(t, app, http.MethodPost, "/api/v1/products", "2", `{"name":"Desk","price":500000,"stock":5}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("customer POST /products = %d, want 403", resp.StatusCode)
	}

	// 3. Admin can update product (200)
	resp = doReq(t, app, http.MethodPut, "/api/v1/products/1", "1", `{"name":"Keyboard Pro","price":175000,"stock":10}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin PUT /products/1 = %d, want 200", resp.StatusCode)
	}

	// 4. Customer cannot update product (403)
	resp = doReq(t, app, http.MethodPut, "/api/v1/products/1", "2", `{"name":"Keyboard Hack","price":1,"stock":999}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("customer PUT /products/1 = %d, want 403", resp.StatusCode)
	}

	// 10. Admin cannot create order as customer (403), even if user_id=2 is in body
	resp = doReq(t, app, http.MethodPost, "/api/v1/orders", "1", `{"user_id":2,"items":[{"product_id":1,"quantity":1}]}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("admin POST /orders = %d, want 403", resp.StatusCode)
	}

	// Customer 2 creates order #1 (qty 2 -> stock 10 -> 8), even if body tries user_id=3
	resp = doReq(t, app, http.MethodPost, "/api/v1/orders", "2", `{"user_id":3,"items":[{"product_id":1,"quantity":2}]}`)
	if resp.StatusCode != http.StatusCreated {
		resp.Body.Close()
		t.Fatalf("customer 2 POST /orders = %d, want 201", resp.StatusCode)
	}
	var created1 struct {
		Data service.OrderDetail `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created1); err != nil {
		t.Fatalf("decode order 1: %v", err)
	}
	resp.Body.Close()
	if created1.Data.UserID != 2 {
		t.Fatalf("order owner = %d, want 2 (must ignore spoofed body user_id)", created1.Data.UserID)
	}

	// Customer 3 creates order #2 (qty 1 -> stock 8 -> 7)
	resp = doReq(t, app, http.MethodPost, "/api/v1/orders", "3", `{"items":[{"product_id":1,"quantity":1}]}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("customer 3 POST /orders = %d, want 201", resp.StatusCode)
	}

	// 5. Admin sees all orders (2 orders)
	resp = doReq(t, app, http.MethodGet, "/api/v1/orders", "1", "")
	var adminOrders struct {
		Data []service.OrderListItem `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&adminOrders)
	resp.Body.Close()
	if len(adminOrders.Data) != 2 {
		t.Fatalf("admin GET /orders count = %d, want 2", len(adminOrders.Data))
	}

	// 6. Customer 2 only sees own order even when passing ?user_id=3
	resp = doReq(t, app, http.MethodGet, "/api/v1/orders?user_id=3", "2", "")
	var custOrders struct {
		Data []service.OrderListItem `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&custOrders)
	resp.Body.Close()
	if len(custOrders.Data) != 1 || custOrders.Data[0].User.ID != 2 {
		t.Fatalf("customer 2 GET /orders = %+v, want only user 2 order", custOrders.Data)
	}

	// 7. Customer 3 cannot view Customer 2's order detail (403)
	resp = doReq(t, app, http.MethodGet, "/api/v1/orders/1", "3", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("customer 3 GET /orders/1 = %d, want 403", resp.StatusCode)
	}

	// 9. Customer 3 cannot cancel Customer 2's order (403)
	resp = doReq(t, app, http.MethodPost, "/api/v1/orders/1/cancel", "3", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("customer 3 cancel order 1 = %d, want 403", resp.StatusCode)
	}

	// 8. Customer 2 can cancel own order (200, stock 7 -> 9)
	resp = doReq(t, app, http.MethodPost, "/api/v1/orders/1/cancel", "2", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("customer 2 cancel own order 1 = %d, want 200", resp.StatusCode)
	}
	if store.products[1].Stock != 9 {
		t.Fatalf("stock after cancel = %d, want 9", store.products[1].Stock)
	}

	// 13. Cancelling the same order again does not restore stock twice
	resp = doReq(t, app, http.MethodPost, "/api/v1/orders/1/cancel", "2", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("idempotent re-cancel = %d, want 200", resp.StatusCode)
	}
	if store.products[1].Stock != 9 {
		t.Fatalf("stock after duplicate cancel = %d, want 9", store.products[1].Stock)
	}
}
